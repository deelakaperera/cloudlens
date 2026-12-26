package aws

import (
	"context"
	"fmt"
	"time"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/aws/aws-sdk-go-v2/service/iam/types"
	"github.com/one2nc/cloudlens/internal/config"
	"github.com/rs/zerolog/log"
)

func GetUsers(cfg awsV2.Config) []IAMUSerResp {
	iamSrv := iam.NewFromConfig(cfg)
	result, err := iamSrv.ListUsers(context.Background(), &iam.ListUsersInput{})
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error in fetching Iam users: ,  err: %v", err))
		return nil
	}
	var users []IAMUSerResp
	for _, u := range result.Users {
		launchTime := u.CreateDate
		localZone, err := config.GetLocalTimeZone() // Empty string loads the local timezone
		if err != nil {
			fmt.Println("Error loading local timezone:", err)
			return nil
		}
		loc, _ := time.LoadLocation(localZone)
		IST := launchTime.In(loc)
		user := &IAMUSerResp{
			UserId:       *u.UserId,
			UserName:     *u.UserName,
			ARN:          *u.Arn,
			CreationTime: IST.Format("Mon Jan _2 15:04:05 2006"),
		}
		users = append(users, *user)
	}
	return users
}

// GetUserGroups lists the IAM groups of the account.
func GetUserGroups(cfg awsV2.Config) ([]IAMUSerGroupResp, error) {
	groups, err := iamPages(context.Background(),
		iam.NewListGroupsPaginator(iam.NewFromConfig(cfg), &iam.ListGroupsInput{}),
		func(o *iam.ListGroupsOutput) []types.Group { return o.Groups })
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error in fetching Iam Groups: , err: %v", err))
		return nil, err
	}
	var userGroups []IAMUSerGroupResp
	for _, u := range groups {
		userGroup := &IAMUSerGroupResp{
			GroupId:   awsV2.ToString(u.GroupId),
			GroupName: awsV2.ToString(u.GroupName),
			ARN:       awsV2.ToString(u.Arn),
			// CreationTime: fmt.Sprintf("%v",*u.CreateDate), Created time is not coming from sdk
		}
		userGroups = append(userGroups, *userGroup)
	}
	return userGroups, nil
}

func GetGroupUsers(cfg awsV2.Config, grpName string) []IAMUSerResp {
	iamSrv := iam.NewFromConfig(cfg)
	result, err := iamSrv.GetGroup(context.Background(), &iam.GetGroupInput{
		GroupName: &grpName,
	})
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error in fetching Iam users of the Group: %s,  err: %v", grpName, err))
		return nil
	}

	var users []IAMUSerResp
	for _, u := range result.Users {
		user := &IAMUSerResp{
			UserId:   *u.UserId,
			UserName: *u.UserName,
			ARN:      *u.Arn,
			// CreationTime: , Created time is not coming from sdk
		}
		users = append(users, *user)
	}
	return users
}

// GetPoliciesOfGrp lists the managed policies attached to the group grpName.
func GetPoliciesOfGrp(cfg awsV2.Config, grpName string) ([]IAMUSerGroupPolicyResponse, error) {
	attached, err := iamPages(context.Background(),
		iam.NewListAttachedGroupPoliciesPaginator(iam.NewFromConfig(cfg), &iam.ListAttachedGroupPoliciesInput{GroupName: &grpName}),
		func(o *iam.ListAttachedGroupPoliciesOutput) []types.AttachedPolicy { return o.AttachedPolicies })
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error in fetching Iam policies of the group %s, err: %v", grpName, err))
		return nil, err
	}
	policies := make([]IAMUSerGroupPolicyResponse, len(attached))
	for i, p := range attached {
		policies[i] = IAMUSerGroupPolicyResponse{PolicyArn: awsV2.ToString(p.PolicyArn), PolicyName: awsV2.ToString(p.PolicyName)}
	}
	return policies, nil
}

// GetPoliciesOfUser lists the managed policies attached to the user usrName. Those
// it gets from its groups are not among them.
func GetPoliciesOfUser(cfg awsV2.Config, usrName string) ([]IAMUSerPolicyResponse, error) {
	attached, err := iamPages(context.Background(),
		iam.NewListAttachedUserPoliciesPaginator(iam.NewFromConfig(cfg), &iam.ListAttachedUserPoliciesInput{UserName: &usrName}),
		func(o *iam.ListAttachedUserPoliciesOutput) []types.AttachedPolicy { return o.AttachedPolicies })
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error in fetching Iam policies of the user %s, err: %v", usrName, err))
		return nil, err
	}
	policies := make([]IAMUSerPolicyResponse, len(attached))
	for i, p := range attached {
		policies[i] = IAMUSerPolicyResponse{PolicyArn: awsV2.ToString(p.PolicyArn), PolicyName: awsV2.ToString(p.PolicyName)}
	}
	return policies, nil
}

// GetIamRoles lists the IAM roles of the account.
func GetIamRoles(cfg awsV2.Config) ([]IamRoleResp, error) {
	result, err := iamPages(context.Background(),
		iam.NewListRolesPaginator(iam.NewFromConfig(cfg), &iam.ListRolesInput{}),
		func(o *iam.ListRolesOutput) []types.Role { return o.Roles })
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error in fetching Iam roles,  err: %v", err))
		return nil, err
	}
	var roles []IamRoleResp
	for _, r := range result {
		role := IamRoleResp{
			RoleId:   awsV2.ToString(r.RoleId),
			RoleName: awsV2.ToString(r.RoleName),
			ARN:      awsV2.ToString(r.Arn),
		}
		if r.CreateDate != nil {
			// UTC, as in the other lists (config.GetLocalTimeZone).
			role.CreationTime = r.CreateDate.UTC().Format("Mon Jan _2 15:04:05 2006")
		}
		roles = append(roles, role)
	}
	return roles, nil
}

// GetPoliciesOfRoles lists the managed policies attached to the role roleName.
func GetPoliciesOfRoles(cfg awsV2.Config, roleName string) ([]IamRolePolicyResponse, error) {
	attached, err := iamPages(context.Background(),
		iam.NewListAttachedRolePoliciesPaginator(iam.NewFromConfig(cfg), &iam.ListAttachedRolePoliciesInput{RoleName: &roleName}),
		func(o *iam.ListAttachedRolePoliciesOutput) []types.AttachedPolicy { return o.AttachedPolicies })
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error in fetching Iam policies of the role %s, err: %v", roleName, err))
		return nil, err
	}
	policies := make([]IamRolePolicyResponse, len(attached))
	for i, p := range attached {
		policies[i] = IamRolePolicyResponse{PolicyArn: awsV2.ToString(p.PolicyArn), PolicyName: awsV2.ToString(p.PolicyName)}
	}
	return policies, nil
}
