package utils

import (
	"fmt"
	"log"
	"os"

	"path/filepath"
	"sort"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"
)

// ListBuckets prints all buckets of the account, sorted by name. Output format
// (the name is last, matching the other parseable formats):
//
//	Bucket: <created RFC3339>, <name>
func ListBuckets(svc *s3.S3) error {
	out, err := svc.ListBuckets(&s3.ListBucketsInput{})
	if err != nil {
		return err
	}
	buckets := out.Buckets
	sort.Slice(buckets, func(i, j int) bool {
		return aws.StringValue(buckets[i].Name) < aws.StringValue(buckets[j].Name)
	})
	for _, b := range buckets {
		fmt.Printf("Bucket: %s, %s\n",
			aws.TimeValue(b.CreationDate).Format(time.RFC3339), aws.StringValue(b.Name))
	}
	return nil
}

// ListObjects prints the objects in a bucket (optionally under a prefix).
// The bucket's own region is looked up first, so it works for buckets outside
// the -region region. max > 0 stops after that many objects and prints
// "Truncated: true" if more exist. Output format (the key is last because it
// may contain commas):
//
//	Object: <size bytes>, <last modified RFC3339>, <storage class>, <key>
//	Truncated: true
//	Total: <n> objects, <bytes> bytes
func ListObjects(sess *session.Session, defaultRegion, bucket, prefix string, max int64) error {
	if bucket == "" {
		return fmt.Errorf("bucket name is required (-b)")
	}
	region, err := s3manager.GetBucketRegion(aws.BackgroundContext(), sess, bucket, defaultRegion)
	if err != nil {
		return fmt.Errorf("cannot get region of bucket %s: %w", bucket, err)
	}
	svc := s3.New(sess, aws.NewConfig().WithRegion(region))

	input := &s3.ListObjectsV2Input{Bucket: aws.String(bucket)}
	if prefix != "" {
		input.Prefix = aws.String(prefix)
	}
	var count, total int64
	truncated := false
	err = svc.ListObjectsV2Pages(input, func(page *s3.ListObjectsV2Output, _ bool) bool {
		for _, obj := range page.Contents {
			if max > 0 && count >= max {
				truncated = true
				return false
			}
			size := aws.Int64Value(obj.Size)
			fmt.Printf("Object: %d, %s, %s, %s\n", size,
				aws.TimeValue(obj.LastModified).Format(time.RFC3339),
				strOr(obj.StorageClass, "-"), aws.StringValue(obj.Key))
			count++
			total += size
		}
		return true
	})
	if err != nil {
		return err
	}
	if truncated {
		fmt.Println("Truncated: true")
	}
	fmt.Printf("Total: %d objects, %d bytes\n", count, total)
	return nil
}

func Download(svc *s3.S3, bucket string, localdir string) {
	var continuationToken *string
	downloader := s3manager.NewDownloaderWithClient(svc)

	for {
		resp, err := svc.ListObjectsV2(&s3.ListObjectsV2Input{
			Bucket:            aws.String(bucket),
			ContinuationToken: continuationToken,
		})
		if err != nil {
			fmt.Println("failed to list objects", err)
			return
		}

		for _, obj := range resp.Contents {
			fmt.Println("Downloading", *obj.Key)

			downloadObject(downloader, bucket, *obj.Key, localdir)
		}

		if !aws.BoolValue(resp.IsTruncated) {
			break
		}
		continuationToken = resp.NextContinuationToken
	}
}

func Upload(svc *s3.S3, bucket string, localdir string) {

	files, err := os.ReadDir(localdir)
	if err != nil {
		log.Fatal(err)
	}

	for _, file := range files {
		UploadFile(svc, bucket, filepath.Join(localdir, file.Name()))
	}

}

func UploadFile(svc *s3.S3, bucket string, localfile string) {
	uploader := s3manager.NewUploaderWithClient(svc)

	file, err := os.Open(localfile)
	if err != nil {
		fmt.Printf("Could not open file: %s\n", err)
		return
	}
	defer file.Close()

	fileName := filepath.Base(localfile)
	// ファイルをアップロード
	result, err := uploader.Upload(&s3manager.UploadInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(fileName),
		Body:   file,
	})

	if err != nil {
		fmt.Printf("Failed to Upload: %s\n", err)
	} else {
		fmt.Printf("Success to Upload: %s\n", result.Location)
	}
}

func downloadObject(downloader *s3manager.Downloader, bucket string, key string, localdir string) {
	localFilePath := filepath.Join(localdir, key)
	file, err := os.Create(localFilePath)
	if err != nil {
		fmt.Println("failed to create file", err)
		return
	}
	defer file.Close()

	_, err2 := downloader.Download(file, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err2 != nil {
		fmt.Println("failed to get object", err)
		return
	}
}
