package aws

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/aws/aws-sdk-go-v2/service/iam/types"
	"github.com/aws/smithy-go"
	"github.com/rs/zerolog/log"
)

// iamInlinePolicy is an inline policy in an IAM describe document.
type iamInlinePolicy struct {
	PolicyName string
	// PolicyDocument is the decoded document (iamPolicyDocument); null when
	// it could not be read.
	PolicyDocument json.RawMessage
	// PolicyDocumentError tells why PolicyDocument is null.
	PolicyDocumentError string `json:",omitempty"`
}

// iamGroupDescription is the describe document of a group. A list that could
// not be read is null and its Error field tells why; an empty list is [].
type iamGroupDescription struct {
	Group                 *types.Group
	Users                 []types.User
	AttachedPolicies      []types.AttachedPolicy
	AttachedPoliciesError string `json:",omitempty"`
	InlinePolicies        []iamInlinePolicy
	InlinePoliciesError   string `json:",omitempty"`
}

// GetIAMGroupDescription returns the JSON describe document of the group
// name: the group, its users, its attached managed policies and its inline
// policies. Failing to read the group or its users fails the call; a failed
// policy call is reported in the document.
func GetIAMGroupDescription(cfg awsV2.Config, name string) (string, error) {
	client := iam.NewFromConfig(cfg)
	ctx := context.Background()

	var d iamGroupDescription
	var err error
	// GetGroup repeats the group on each page of users.
	d.Users, err = iamPages(ctx, iam.NewGetGroupPaginator(client, &iam.GetGroupInput{GroupName: &name}),
		func(o *iam.GetGroupOutput) []types.User {
			d.Group = o.Group
			return o.Users
		})
	if err == nil && d.Group == nil {
		err = fmt.Errorf("IAM group %s not found", name)
	}
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error describing IAM group %s: %v", name, err))
		return "", err
	}

	d.AttachedPolicies, err = iamPages(ctx,
		iam.NewListAttachedGroupPoliciesPaginator(client, &iam.ListAttachedGroupPoliciesInput{GroupName: &name}),
		func(o *iam.ListAttachedGroupPoliciesOutput) []types.AttachedPolicy { return o.AttachedPolicies })
	d.AttachedPoliciesError = iamErrorText(err)

	names, err := iamPages(ctx,
		iam.NewListGroupPoliciesPaginator(client, &iam.ListGroupPoliciesInput{GroupName: &name}),
		func(o *iam.ListGroupPoliciesOutput) []string { return o.PolicyNames })
	d.InlinePoliciesError = iamErrorText(err)
	if err == nil {
		d.InlinePolicies = iamInlinePolicies(names, func(policy string) (*string, error) {
			out, err := client.GetGroupPolicy(ctx, &iam.GetGroupPolicyInput{GroupName: &name, PolicyName: &policy})
			if err != nil {
				return nil, err
			}
			return out.PolicyDocument, nil
		})
	}
	return marshalIAM(d)
}

// iamPager is implemented by the paginators of the IAM client, whose pages
// are of type O.
type iamPager[O any] interface {
	HasMorePages() bool
	NextPage(ctx context.Context, optFns ...func(*iam.Options)) (*O, error)
}

// iamPages reads every page of p and returns the items of all of them. The
// result is not nil on success, so it marshals as [] when empty; when a page
// fails it is nil.
func iamPages[O, T any](ctx context.Context, p iamPager[O], items func(*O) []T) ([]T, error) {
	all := []T{}
	for p.HasMorePages() {
		page, err := p.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		all = append(all, items(page)...)
	}
	return all, nil
}

// iamInlinePolicies reads the document of each named inline policy with get,
// which returns it as the API does (URL-encoded). A failed get is reported in
// that policy's PolicyDocumentError. The order of names is kept.
func iamInlinePolicies(names []string, get func(name string) (*string, error)) []iamInlinePolicy {
	out := make([]iamInlinePolicy, len(names))
	_ = eksParallel(len(names), func(i int) error {
		out[i].PolicyName = names[i]
		doc, err := get(names[i])
		if err != nil {
			out[i].PolicyDocumentError = iamErrorText(err)
			return nil
		}
		out[i].PolicyDocument = iamPolicyDocument(doc)
		return nil
	})
	return out
}

// iamPolicyDocument decodes a policy document as the IAM API returns it
// (percent-encoded JSON) into JSON that can be embedded in a describe
// document. A document that is already plain JSON is kept as is; one that is
// not JSON even when decoded becomes a JSON string. nil when doc is unset.
func iamPolicyDocument(doc *string) json.RawMessage {
	s := strings.TrimSpace(awsV2.ToString(doc))
	if s == "" {
		return nil
	}
	if json.Valid([]byte(s)) {
		return json.RawMessage(s)
	}
	// PathUnescape, not QueryUnescape: in RFC 3986 encoding "+" is a plus.
	if dec, err := url.PathUnescape(s); err == nil {
		s = dec
	}
	if json.Valid([]byte(s)) {
		return json.RawMessage(s)
	}
	b, err := json.Marshal(s)
	if err != nil {
		return nil
	}
	return b
}

// iamErrorText is the text of a failed sub-call shown in a describe document:
// "<code>: <message>" for an API error; "" when err is nil.
func iamErrorText(err error) string {
	if err == nil {
		return ""
	}
	log.Info().Msg(fmt.Sprintf("Error reading IAM policies: %v", err))
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		return apiErr.ErrorCode() + ": " + apiErr.ErrorMessage()
	}
	return err.Error()
}

// marshalIAM formats a describe document. Policy documents keep their "<",
// ">" and "&" readable rather than as \u003c escapes.
func marshalIAM(v any) (string, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return strings.TrimRight(b.String(), "\n"), nil
}
