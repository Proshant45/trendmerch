package storage

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"trendmerch-api/internal/config"
)

type R2ImageSigner struct {
	bucket        string
	publicBaseURL string
	ttl           time.Duration
	presigner     *s3.PresignClient
	now           func() time.Time
}

func NewR2ImageSigner(ctx context.Context, cfg config.StorageConfig) (*R2ImageSigner, error) {
	if !cfg.Configured() {
		return nil, fmt.Errorf("r2 storage is not configured")
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx,
		awsconfig.WithRegion(cfg.R2Region),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(cfg.R2AccessKeyID, cfg.R2SecretAccessKey, "")),
	)
	if err != nil {
		return nil, fmt.Errorf("load r2 config: %w", err)
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(cfg.R2EndpointURL)
		o.UsePathStyle = true
	})

	return &R2ImageSigner{
		bucket:        cfg.R2Bucket,
		publicBaseURL: strings.TrimRight(cfg.R2PublicBaseURL, "/"),
		ttl:           cfg.R2PresignTTL,
		presigner:     s3.NewPresignClient(client),
		now:           time.Now,
	}, nil
}

func (s *R2ImageSigner) PresignImageUpload(ctx context.Context, objectKey string, contentType string, contentLength int64) (string, string, time.Time, error) {
	if s == nil || s.presigner == nil {
		return "", "", time.Time{}, fmt.Errorf("r2 storage is not configured")
	}

	result, err := s.presigner.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(s.bucket),
		Key:           aws.String(objectKey),
		ContentType:   aws.String(contentType),
		ContentLength: aws.Int64(contentLength),
	}, s3.WithPresignExpires(s.ttl))
	if err != nil {
		return "", "", time.Time{}, fmt.Errorf("presign r2 put object: %w", err)
	}

	return result.URL, s.PublicURL(objectKey), s.now().Add(s.ttl), nil
}

func (s *R2ImageSigner) PublicURL(objectKey string) string {
	escapedPath := (&url.URL{Path: strings.TrimLeft(objectKey, "/")}).EscapedPath()
	return s.publicBaseURL + "/" + escapedPath
}
