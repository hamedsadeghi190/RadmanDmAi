package objectstore

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// S3 implements the object storage contract against AWS S3 and S3-compatible services.
type S3 struct {
	client *minio.Client
	bucket string
}

func NewS3(ctx context.Context, endpoint, accessKey, secretKey, bucket, region string) (*S3, error) {
	u, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || (u.Path != "" && u.Path != "/") || u.RawQuery != "" {
		return nil, fmt.Errorf("S3_ENDPOINT must be an http(s) URL containing only scheme and host")
	}
	if accessKey == "" || secretKey == "" || bucket == "" {
		return nil, fmt.Errorf("S3_ACCESS_KEY, S3_SECRET_KEY and S3_BUCKET are required for S3 storage")
	}
	if region == "" { region = "us-east-1" }
	client, err := minio.New(u.Host, &minio.Options{
		Creds: credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: u.Scheme == "https",
		Region: region,
	})
	if err != nil { return nil, fmt.Errorf("create S3 client: %w", err) }
	s := &S3{client: client, bucket: bucket}
	exists, err := client.BucketExists(ctx, bucket)
	if err != nil { return nil, fmt.Errorf("check S3 bucket: %w", err) }
	if !exists {
		if err = client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{Region: region}); err != nil {
			// Another API/worker replica may have created the bucket concurrently.
			exists, checkErr := client.BucketExists(ctx, bucket)
			if checkErr != nil || !exists { return nil, fmt.Errorf("create S3 bucket: %w", err) }
		}
	}
	return s, nil
}

func (s *S3) Put(ctx context.Context, key string, source io.Reader, size int64, contentType string) error {
	if err := validKey(key); err != nil { return err }
	_, err := s.client.PutObject(ctx, s.bucket, key, source, size, minio.PutObjectOptions{ContentType: contentType})
	if err != nil { return fmt.Errorf("upload S3 object: %w", err) }
	return nil
}

func (s *S3) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if err := validKey(key); err != nil { return nil, err }
	obj, err := s.client.GetObject(ctx, s.bucket, key, minio.GetObjectOptions{})
	if err != nil { return nil, fmt.Errorf("open S3 object: %w", err) }
	if _, err = obj.Stat(); err != nil { _ = obj.Close(); return nil, fmt.Errorf("stat S3 object: %w", err) }
	return obj, nil
}

func (s *S3) Delete(ctx context.Context, key string) error {
	if err := validKey(key); err != nil { return err }
	if err := s.client.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{}); err != nil {
		return fmt.Errorf("delete S3 object: %w", err)
	}
	return nil
}

func validKey(key string) error {
	if key == "" || strings.HasPrefix(key, "/") || strings.Contains(key, "\\") {
		return fmt.Errorf("invalid object storage key")
	}
	for _, part := range strings.Split(key, "/") {
		if part == "" || part == "." || part == ".." { return fmt.Errorf("invalid object storage key") }
	}
	return nil
}
