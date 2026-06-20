package sdk

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"strconv"
	"strings"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type Storage struct {
	client        *s3.Client
	bucket        string
	publicBaseURL string
	usePathStyle  bool
}

func NewStorage(ctx context.Context) (*Storage, error) {
	endpoint := os.Getenv("S3_ENDPOINT")
	region := os.Getenv("AWS_REGION")
	bucket := os.Getenv("S3_BUCKET")
	publicBaseURL := os.Getenv("S3_PUBLIC_BASE_URL")
	usePathStyle := parseBoolEnv("S3_USE_PATH_STYLE", true)

	if endpoint == "" || region == "" || bucket == "" || publicBaseURL == "" {
		return nil, fmt.Errorf("s3 env vars are not fully configured")
	}

	cfg, err := awsconfig.LoadDefaultConfig(
		ctx,
		awsconfig.WithRegion(region),
		awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(
				os.Getenv("AWS_ACCESS_KEY_ID"),
				os.Getenv("AWS_SECRET_ACCESS_KEY"),
				"",
			),
		),
	)
	if err != nil {
		return nil, err
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = &endpoint
		o.UsePathStyle = usePathStyle
	})

	return &Storage{
		client:        client,
		bucket:        bucket,
		publicBaseURL: strings.TrimRight(publicBaseURL, "/"),
		usePathStyle:  usePathStyle,
	}, nil
}

func (s *Storage) UploadImage(ctx context.Context, key string, body io.Reader, contentType string) (string, error) {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      &s.bucket,
		Key:         &key,
		Body:        body,
		ContentType: &contentType,
	})
	if err != nil {
		return "", err
	}

	return s.PublicURL(key), nil
}

func (s *Storage) PublicURL(key string) string {
	escapedKey := url.PathEscape(key)
	if s.usePathStyle {
		return fmt.Sprintf("%s/%s/%s", s.publicBaseURL, s.bucket, escapedKey)
	}
	return fmt.Sprintf("%s/%s", s.publicBaseURL, escapedKey)
}

func parseBoolEnv(key string, defaultValue bool) bool {
	raw := os.Getenv(key)
	if raw == "" {
		return defaultValue
	}
	parsed, err := strconv.ParseBool(raw)
	if err != nil {
		return defaultValue
	}
	return parsed
}
