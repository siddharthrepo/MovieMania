package services

import (
	"context"
	"io"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go/logging"
)

type S3Service struct {
	client *s3.Client
	bucket string
	expiry time.Duration
}

func NewS3Service() (*S3Service, error) {
	bucket := os.Getenv("AWS_S3_BUCKET")
	if bucket == "" {
		bucket = "movie-streaming-bucket"
	}

	expiryStr := os.Getenv("AWS_PRESIGNED_URL_EXPIRY")
	expiry := time.Duration(900) * time.Second // default 15 minutes
	if expiryStr != "" {
		if seconds, err := time.ParseDuration(expiryStr + "s"); err == nil {
			expiry = seconds
		}
	}

	env := os.Getenv("ENV")
	var cfg aws.Config
	var err error

	if env == "local" {
		// LocalStack configuration
		localEndpoint := os.Getenv("LOCALSTACK_ENDPOINT")
		if localEndpoint == "" {
			localEndpoint = "http://localhost:4566"
		}

		cfg, err = config.LoadDefaultConfig(context.Background(),
			config.WithRegion(os.Getenv("AWS_REGION")),
			config.WithEndpointResolverWithOptions(
				aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
					return aws.Endpoint{
						URL:               localEndpoint,
						SigningRegion:     os.Getenv("AWS_REGION"),
						HostnameImmutable: true,
					}, nil
				}),
			),
			config.WithLogger(logging.NewStandardLogger(os.Stderr)),
		)
	} else {
		// Remote AWS S3 configuration
		cfg, err = config.LoadDefaultConfig(context.Background(),
			config.WithLogger(logging.NewStandardLogger(os.Stderr)),
		)
	}

	if err != nil {
		return nil, err
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		// Force path style for LocalStack
		if env == "local" {
			o.UsePathStyle = true
		}
	})

	return &S3Service{
		client: client,
		bucket: bucket,
		expiry: expiry,
	}, nil
}

func (s *S3Service) GenerateUploadURL(ctx context.Context, s3Key string) (string, error) {
	presignerClient := s3.NewPresignClient(s.client)

	putRequest := &s3.PutObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(s3Key),
	}

	presignResult, err := presignerClient.PresignPutObject(ctx, putRequest,
		func(opts *s3.PresignOptions) {
			opts.Expires = s.expiry
		},
	)
	if err != nil {
		return "", err
	}

	return presignResult.URL, nil
}

func (s *S3Service) GenerateStreamURL(ctx context.Context, s3Key string) (string, error) {
	presignerClient := s3.NewPresignClient(s.client)

	getRequest := &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(s3Key),
	}

	// Streaming URL valid for 1 hour
	presignResult, err := presignerClient.PresignGetObject(ctx, getRequest,
		func(opts *s3.PresignOptions) {
			opts.Expires = time.Duration(3600) * time.Second
		},
	)
	if err != nil {
		return "", err
	}

	return presignResult.URL, nil
}

func (s *S3Service) DeleteVideoFromS3(ctx context.Context, s3Key string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(s3Key),
	})
	return err
}

func (s *S3Service) DeleteThumbnailFromS3(ctx context.Context, thumbnailKey string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(thumbnailKey),
	})
	return err
}

// GetObject downloads an object from S3 and returns its body as an io.ReadCloser
func (s *S3Service) GetObject(ctx context.Context, s3Key string) (io.ReadCloser, error) {
	result, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(s3Key),
	})
	if err != nil {
		return nil, err
	}
	return result.Body, nil
}

// PutObject uploads an object to S3 from an io.Reader
func (s *S3Service) PutObject(ctx context.Context, s3Key string, body io.Reader, size int64) error {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(s.bucket),
		Key:           aws.String(s3Key),
		Body:          body,
		ContentLength: aws.Int64(size),
	})
	return err
}
