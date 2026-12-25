package aws

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
	"github.com/one2nc/cloudlens/internal/config"
	"github.com/rs/zerolog/log"
)

type BucketResp struct {
	BucketName   string
	CreationTime string
	Region       string
}

type Presigner struct {
	PresignClient *s3.PresignClient
}

func ListBuckets(cfg aws.Config) ([]BucketResp, error) {
	var bucketInfo []BucketResp
	s3Client := s3.NewFromConfig(cfg)
	lbop, err := s3Client.ListBuckets(context.Background(), &s3.ListBucketsInput{})
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error in listing buckets. err: %v", err))
		return nil, err
	}
	for _, buc := range lbop.Buckets {
		launchTime := buc.CreationDate
		localZone, err := config.GetLocalTimeZone() // Empty string loads the local timezone
		if err != nil {
			fmt.Println("Error loading local timezone:", err)
			return nil, err
		}
		loc, _ := time.LoadLocation(localZone)
		IST := launchTime.In(loc)
		bucketresp := &BucketResp{BucketName: *buc.Name, CreationTime: IST.Format("Mon Jan _2 15:04:05 2006")}
		bucketInfo = append(bucketInfo, *bucketresp)
	}
	return bucketInfo, nil
}

func GetInfoAboutBucket(cfg aws.Config, bucketName string, delimiter string, prefix string) (*s3.ListObjectsV2Output, error) {
	s3Serv := *s3.NewFromConfig(cfg)
	result, err := s3Serv.ListObjectsV2(context.Background(), &s3.ListObjectsV2Input{
		Bucket:    &bucketName,
		Delimiter: &delimiter,
		Prefix:    &prefix})
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error is here: %v", err))
		return nil, err
	}
	return result, nil
}

func GetPreSignedUrl(cfg aws.Config, bucketName, key string) string {
	s3Serv := *s3.NewFromConfig(cfg)
	input := &s3.GetObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(key),
	}
	psClient := s3.NewPresignClient(&s3Serv, s3.WithPresignExpires(15*time.Minute))
	res, _ := psClient.PresignGetObject(context.Background(), input)
	return res.URL
}

// DownloadObject saves the object at key into dir, creating dir if needed, and
// returns the saved file's path and size. A leading "~" in dir is the home directory.
func DownloadObject(cfg aws.Config, bucketName, key, dir string) (string, int64, error) {
	dir, err := config.ExpandHome(dir)
	if err != nil {
		return "", 0, fmt.Errorf("resolve download folder: %w", err)
	}
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return "", 0, fmt.Errorf("create download folder: %w", err)
	}
	files := strings.Split(key, "/")
	objectName := files[len(files)-1]
	p := filepath.Join(dir, objectName)
	log.Info().Msg(fmt.Sprintf("path: %v", p))
	f, err := os.Create(p)
	if err != nil {
		return "", 0, fmt.Errorf("create file: %w", err)
	}
	defer f.Close()
	downloader := manager.NewDownloader(s3.NewFromConfig(cfg))
	n, err := downloader.Download(context.Background(), f, &s3.GetObjectInput{
		Bucket: &bucketName,
		Key:    &key,
	})
	if err != nil {
		_ = f.Close()
		_ = os.Remove(p)
		return "", 0, fmt.Errorf("download %s: %w", objectName, err)
	}

	return p, n, nil
}

// S3 error codes for a bucket that has no such configuration. They are not
// modeled as typed errors in the SDK, so match on the API error code.
const (
	errCodeNoEncryptionConfig = "ServerSideEncryptionConfigurationNotFoundError"
	errCodeNoLifecycleConfig  = "NoSuchLifecycleConfiguration"
)

func isAPIErrorCode(err error, code string) bool {
	var apiErr smithy.APIError
	return errors.As(err, &apiErr) && apiErr.ErrorCode() == code
}

// BucketConfig returns cfg set to the bucket's own region. The SDK does not
// follow S3 region redirects, so per-bucket calls to a bucket outside the
// session region fail unless they are signed for that bucket's region. When
// the lookup fails, cfg is returned unchanged.
func BucketConfig(cfg aws.Config, bucketName string) aws.Config {
	region, err := manager.GetBucketRegion(context.Background(), s3.NewFromConfig(cfg), bucketName)
	if err != nil {
		log.Debug().Err(err).Msgf("lookup region of bucket %q, using %q", bucketName, cfg.Region)
		return cfg
	}
	if region == "" || region == cfg.Region {
		return cfg
	}
	bucketCfg := cfg.Copy()
	bucketCfg.Region = region
	return bucketCfg
}

// GetBuckEncryption returns the bucket's default encryption configuration,
// or nil when the bucket has none.
func GetBuckEncryption(cfg aws.Config, bucketName string) (*types.ServerSideEncryptionConfiguration, error) {
	s3Serv := s3.NewFromConfig(cfg)
	sse, err := s3Serv.GetBucketEncryption(context.Background(), &s3.GetBucketEncryptionInput{
		Bucket: &bucketName,
	})
	if err != nil {
		if isAPIErrorCode(err, errCodeNoEncryptionConfig) {
			return nil, nil
		}
		return nil, err
	}
	return sse.ServerSideEncryptionConfiguration, nil
}

// GetBuckLifecycle returns the bucket's lifecycle rules, or nil when the
// bucket has no lifecycle configuration.
func GetBuckLifecycle(cfg aws.Config, bucketName string) ([]types.LifecycleRule, error) {
	s3Serv := s3.NewFromConfig(cfg)
	blc, err := s3Serv.GetBucketLifecycleConfiguration(context.Background(), &s3.GetBucketLifecycleConfigurationInput{
		Bucket: &bucketName,
	})
	if err != nil {
		if isAPIErrorCode(err, errCodeNoLifecycleConfig) {
			return nil, nil
		}
		return nil, err
	}
	return blc.Rules, nil
}
