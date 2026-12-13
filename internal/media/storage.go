package media

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

const storageTimeout = 30 * time.Second

// objectHeaders are stored with a file and sent whenever it is downloaded.
type objectHeaders struct {
	ContentType        string
	CacheControl       string
	ContentDisposition string // Empty to let the browser decide.
}

// putObject stores body under key, replacing any file already there.
func (s *Service) putObject(ctx context.Context, bucket, key string, body []byte, headers objectHeaders) error {
	ctx, cancel := context.WithTimeout(ctx, storageTimeout)
	defer cancel()

	input := &s3.PutObjectInput{
		Bucket:        aws.String(bucket),
		Key:           aws.String(key),
		Body:          bytes.NewReader(body),
		ContentLength: aws.Int64(int64(len(body))),
		ContentType:   aws.String(headers.ContentType),
		CacheControl:  aws.String(headers.CacheControl),
	}

	if headers.ContentDisposition != "" {
		input.ContentDisposition = aws.String(headers.ContentDisposition)
	}

	if _, err := s.s3.PutObject(ctx, input); err != nil {
		return fmt.Errorf("store %s: %w", key, err)
	}

	return nil
}

// deleteObject removes the file under key. A missing file is not an error.
func (s *Service) deleteObject(ctx context.Context, bucket, key string) error {
	ctx, cancel := context.WithTimeout(ctx, storageTimeout)
	defer cancel()

	if _, err := s.s3.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}); err != nil {
		return fmt.Errorf("delete %s: %w", key, err)
	}

	return nil
}

// objectLink returns a signed address that downloads the file under key until
// it expires. Signing happens locally, without asking the storage.
func (s *Service) objectLink(ctx context.Context, bucket, key string, lifetime time.Duration) (string, error) {
	req, err := s.presign.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(lifetime))
	if err != nil {
		return "", fmt.Errorf("sign link to %s: %w", key, err)
	}

	return req.URL, nil
}
