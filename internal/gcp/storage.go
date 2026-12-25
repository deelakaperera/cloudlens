package gcp

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"cloud.google.com/go/storage"
	"github.com/dustin/go-humanize"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/config"
	"github.com/rs/zerolog/log"
	"google.golang.org/api/iterator"
)

func ListBuckets(ctx context.Context) ([]StorageResp, error) {
	var bucketInfo []StorageResp

	client, err := storage.NewClient(ctx)
	if err != nil {
		return bucketInfo, err
	}
	project := ctx.Value(internal.KeyActiveProject).(string)
	it := client.Buckets(ctx, project)

	for {
		bucket, err := it.Next()
		if err != nil {
			if err == iterator.Done {
				break
			}
			log.Printf("Error fetching bucket: %v", err)
			break
		}

		launchTime := bucket.Created
		localZone, err := config.GetLocalTimeZone() // Empty string loads the local timezone
		if err != nil {
			log.Print("Error loading local timezone:", err)
			return nil, err
		}
		loc, _ := time.LoadLocation(localZone)
		IST := launchTime.In(loc)
		storageResp := &StorageResp{BucketName: bucket.Name, CreationTime: IST.Format("Mon Jan _2 15:04:05 2006")}
		bucketInfo = append(bucketInfo, *storageResp)
	}

	return bucketInfo, nil
}

func GetInfoAboutBucket(ctx context.Context) ([]StorageObjResp, error) {
	objs := []StorageObjResp{}
	client, err := storage.NewClient(ctx)
	if err != nil {

		return objs, err
	}
	defer client.Close()
	bucketName := fmt.Sprintf("%v", ctx.Value(internal.BucketName))
	fn := fmt.Sprintf("%v", ctx.Value(internal.FolderName))
	query := &storage.Query{Delimiter: "/", Prefix: fn} // List all objects in the bucket.
	it := client.Bucket(bucketName).Objects(ctx, query)

	// Iterate through the objects in the bucket.
	for {
		attrs, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return objs, err
		}

		obj := StorageObjResp{}

		if attrs.Prefix != "" {
			obj.Name = attrs.Prefix
			obj.ObjectType = internal.FOLDER_TYPE
			obj.Size = internal.NONE
			obj.LastModified = internal.NONE
			obj.StorageClass = internal.NONE
		} else {
			if attrs.Name == fn {
				continue
			}
			// remove folder name from file name
			splitName := strings.Split(attrs.Name, "/")
			obj.Name = splitName[len(splitName)-1]
			obj.ObjectType = internal.FILE_TYPE
			obj.Size = humanize.Bytes(uint64(attrs.Size))
			obj.StorageClass = attrs.StorageClass
			obj.SizeInBytes = attrs.Size

			launchTime := attrs.Updated
			localZone, err := config.GetLocalTimeZone() // Empty string loads the local timezone
			if err != nil {
				log.Print("Error loading local timezone:", err)
				continue
			}
			loc, _ := time.LoadLocation(localZone)
			IST := launchTime.In(loc)
			obj.LastModified = IST.Format("Mon Jan _2 15:04:05 2006")
		}

		// remove parent folder name from child folder name
		if strings.Contains(obj.Name, "/") {
			pathList := strings.Split(obj.Name, "/")
			if len(pathList) > 2 {
				obj.Name = pathList[len(pathList)-2] + "/"
			}
		}
		objs = append(objs, obj)
	}

	return objs, nil
}

// DownloadObject saves the object path+fileName into dir, creating dir if needed,
// and returns the saved file's path and size. A leading "~" in dir is the home directory.
func DownloadObject(ctx context.Context, bucketName, path, fileName, dir string) (string, int64, error) {
	dir, err := config.ExpandHome(dir)
	if err != nil {
		return "", 0, fmt.Errorf("resolve download folder: %w", err)
	}
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return "", 0, fmt.Errorf("create download folder: %w", err)
	}

	client, err := storage.NewClient(ctx)
	if err != nil {
		return "", 0, fmt.Errorf("create storage client: %w", err)
	}
	defer client.Close()

	reader, err := client.Bucket(bucketName).Object(fmt.Sprintf("%v%v", path, fileName)).NewReader(ctx)
	if err != nil {
		return "", 0, fmt.Errorf("open %s: %w", fileName, err)
	}
	defer reader.Close()

	localFilePath := filepath.Join(dir, fileName)
	localFile, err := os.Create(localFilePath)
	if err != nil {
		return "", 0, fmt.Errorf("create file: %w", err)
	}
	defer localFile.Close()

	n, err := io.Copy(localFile, reader)
	if err != nil {
		_ = localFile.Close()
		_ = os.Remove(localFilePath)
		return "", 0, fmt.Errorf("download %s: %w", fileName, err)
	}

	return localFilePath, n, nil
}

func GetPreSignedUrl(ctx context.Context, bucketName string, path string, fileName string) string {

	client, err := storage.NewClient(ctx)
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Failed to create client: %v", err))
		return ""
	}
	defer client.Close()

	// Open the Google Cloud Storage object for reading.
	url, err := client.Bucket(bucketName).SignedURL(fmt.Sprintf("%v%v", path, fileName), &storage.SignedURLOptions{
		Method:  "GET",
		Expires: time.Now().Add(time.Hour),
	})
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Failed to open object for reading: %v", err))
		return ""
	}
	return url
}
