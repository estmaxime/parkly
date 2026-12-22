package s3

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/credentials"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3Client struct {
	client                     *s3.Client
	presignClient              *s3.PresignClient
	uploader                   *manager.Uploader
	downloader                 *manager.Downloader
	bucketName                 string
	uploadLinkExpirationTime   time.Duration
	downloadLinkExpirationTime time.Duration
}

func NewClient(ctx context.Context, cfg *Config) (*S3Client, error) {
	const r2Session = ""
	awsCfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(cfg.Region),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, r2Session)),
		config.WithEndpointResolverWithOptions(aws.EndpointResolverWithOptionsFunc(
			func(service, region string, options ...interface{}) (aws.Endpoint, error) {
				return aws.Endpoint{
					URL: cfg.Endpoint,
				}, nil
			},
		)),
		// Newer SDKs add checksums to every upload and ask for them on every
		// download by default, which not every S3-compatible store supports.
		config.WithRequestChecksumCalculation(aws.RequestChecksumCalculationWhenRequired),
		config.WithResponseChecksumValidation(aws.ResponseChecksumValidationWhenRequired),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	client := s3.NewFromConfig(awsCfg)

	// The uploader doesn't take this setting from the client.
	uploader := manager.NewUploader(client, func(u *manager.Uploader) {
		u.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
	})

	return &S3Client{
		client:                     client,
		presignClient:              s3.NewPresignClient(client),
		uploader:                   uploader,
		downloader:                 manager.NewDownloader(client),
		bucketName:                 cfg.BucketName,
		uploadLinkExpirationTime:   cfg.UploadLinkExpirationTime,
		downloadLinkExpirationTime: cfg.DownloadLinkExpirationTime,
	}, nil
}

func (s *S3Client) GetBucketName() string {
	return s.bucketName
}

func (s *S3Client) TestConnection(ctx context.Context) error {
	const op = "s3.TestConnection"
	_, err := s.client.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(s.bucketName),
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// UploadFile now takes an io.Reader, making it infinitely more flexible.
// It uses manager.Uploader to handle large files via concurrent multipart uploads.
func (s *S3Client) UploadFile(ctx context.Context, body io.Reader, contentType, key string) error {
	const op = "s3.UploadFile"

	_, err := s.uploader.Upload(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucketName),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
		Body:        body,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// DownloadFile utilizes manager.Downloader for concurrent chunk downloads.
func (s *S3Client) DownloadFile(ctx context.Context, key string, downloadTo string) (err error) {
	const op = "s3.DownloadFile"

	outFile, err := os.Create(downloadTo)
	if err != nil {
		return fmt.Errorf("%s: failed to create file: %w", op, err)
	}

	success := false
	defer func() {
		outFile.Close()
		if !success {
			os.Remove(downloadTo)
		}
	}()

	_, err = s.downloader.Download(ctx, outFile, &s3.GetObjectInput{
		Bucket: aws.String(s.bucketName),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	success = true
	return nil
}

// CreateUploadLink no longer takes a body payload.
func (s *S3Client) CreateUploadLink(ctx context.Context, contentType, key string) (string, error) {
	req, err := s.presignClient.PresignPutObject(ctx, &s3.PutObjectInput{

		Bucket:      aws.String(s.bucketName),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
	}, s3.WithPresignExpires(s.uploadLinkExpirationTime))

	if err != nil {
		return "", fmt.Errorf("failed to presign upload link: %w", err)
	}
	return req.URL, nil
}

func (s *S3Client) CreateDownloadLink(ctx context.Context, key string) (string, error) {
	req, err := s.presignClient.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucketName),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(s.downloadLinkExpirationTime))

	if err != nil {
		return "", fmt.Errorf("failed to presign download link: %w", err)
	}
	return req.URL, nil
}
