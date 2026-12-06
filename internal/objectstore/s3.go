package objectstore

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"

	"pastebox/internal/app"
	"pastebox/internal/config"
)

const (
	DefaultMultipartPartSize int64 = 8 << 20
	maxMultipartParts        int64 = 9999
	maxPartUploadAttempts          = 3
)

type S3Store struct {
	client            *s3.Client
	bucket            string
	multipartPartSize int64
}

func NewS3Store(cfg config.S3Config) (*S3Store, error) {
	if cfg.Endpoint == "" {
		return nil, errors.New("s3 endpoint is required")
	}
	if cfg.Bucket == "" {
		return nil, errors.New("s3 bucket is required")
	}
	if cfg.Region == "" {
		return nil, errors.New("s3 region is required")
	}
	if cfg.AccessKey == "" || cfg.SecretKey == "" {
		return nil, errors.New("s3 access key and secret key are required")
	}

	awsCfg := aws.Config{
		Region:      cfg.Region,
		Credentials: credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, ""),
	}
	client := s3.NewFromConfig(awsCfg, func(options *s3.Options) {
		options.BaseEndpoint = aws.String(cfg.Endpoint)
		options.UsePathStyle = cfg.UsePathStyle
	})
	return &S3Store{
		client:            client,
		bucket:            cfg.Bucket,
		multipartPartSize: DefaultMultipartPartSize,
	}, nil
}

func (s *S3Store) SetMultipartPartSize(partSize int64) {
	if partSize > 0 {
		s.multipartPartSize = partSize
	}
}

func (s *S3Store) effectivePartSize(totalSize int64) int64 {
	partSize := s.multipartPartSize
	if partSize <= 0 {
		partSize = DefaultMultipartPartSize
	}
	if totalSize > partSize*maxMultipartParts {
		partSize = (totalSize + maxMultipartParts - 1) / maxMultipartParts
	}
	return partSize
}

func (s *S3Store) PutObject(ctx context.Context, key string, content []byte, contentType string) error {
	return s.PutObjectStream(ctx, key, bytes.NewReader(content), int64(len(content)), contentType)
}

func (s *S3Store) PutObjectStream(ctx context.Context, key string, content io.Reader, size int64, contentType string) error {
	partSize := s.effectivePartSize(size)
	if size > partSize {
		return s.putObjectMultipart(ctx, key, content, size, contentType, partSize)
	}
	input := &s3.PutObjectInput{
		Bucket:        aws.String(s.bucket),
		Key:           aws.String(key),
		Body:          content,
		ContentLength: aws.Int64(size),
	}
	if contentType != "" {
		input.ContentType = aws.String(contentType)
	}
	if _, err := s.client.PutObject(ctx, input); err != nil {
		return fmt.Errorf("s3 put object %q: %w", key, err)
	}
	return nil
}

func (s *S3Store) putObjectMultipart(ctx context.Context, key string, content io.Reader, size int64, contentType string, partSize int64) (retErr error) {
	createInput := &s3.CreateMultipartUploadInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	}
	if contentType != "" {
		createInput.ContentType = aws.String(contentType)
	}
	created, err := s.client.CreateMultipartUpload(ctx, createInput)
	if err != nil {
		return fmt.Errorf("s3 create multipart upload %q: %w", key, err)
	}
	uploadID := aws.ToString(created.UploadId)
	if uploadID == "" {
		return fmt.Errorf("s3 create multipart upload %q: empty upload id", key)
	}
	defer func() {
		if retErr != nil {
			abortCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer cancel()
			_, _ = s.client.AbortMultipartUpload(abortCtx, &s3.AbortMultipartUploadInput{
				Bucket:   aws.String(s.bucket),
				Key:      aws.String(key),
				UploadId: aws.String(uploadID),
			})
		}
	}()

	buf := make([]byte, partSize)
	var (
		completedParts []s3types.CompletedPart
		remaining      = size
		partNumber     int32
	)
	for remaining > 0 {
		partNumber++
		toRead := partSize
		if remaining < toRead {
			toRead = remaining
		}
		n, readErr := io.ReadFull(content, buf[:toRead])
		if readErr != nil && !errors.Is(readErr, io.ErrUnexpectedEOF) && !errors.Is(readErr, io.EOF) {
			return fmt.Errorf("read multipart chunk %d for %q: %w", partNumber, key, readErr)
		}
		if int64(n) != toRead {
			return fmt.Errorf("short multipart chunk %d for %q: got %d want %d", partNumber, key, n, toRead)
		}
		partPayload := buf[:n]
		etag, uploadErr := s.uploadPartWithRetry(ctx, key, uploadID, partNumber, partPayload)
		if uploadErr != nil {
			return uploadErr
		}
		completedParts = append(completedParts, s3types.CompletedPart{
			ETag:       aws.String(etag),
			PartNumber: aws.Int32(partNumber),
		})
		remaining -= int64(n)
	}

	if _, err := s.client.CompleteMultipartUpload(ctx, &s3.CompleteMultipartUploadInput{
		Bucket:   aws.String(s.bucket),
		Key:      aws.String(key),
		UploadId: aws.String(uploadID),
		MultipartUpload: &s3types.CompletedMultipartUpload{
			Parts: completedParts,
		},
	}); err != nil {
		return fmt.Errorf("s3 complete multipart upload %q: %w", key, err)
	}
	return nil
}

func (s *S3Store) uploadPartWithRetry(ctx context.Context, key string, uploadID string, partNumber int32, payload []byte) (string, error) {
	var lastErr error
	for attempt := 1; attempt <= maxPartUploadAttempts; attempt++ {
		out, err := s.client.UploadPart(ctx, &s3.UploadPartInput{
			Bucket:        aws.String(s.bucket),
			Key:           aws.String(key),
			UploadId:      aws.String(uploadID),
			PartNumber:    aws.Int32(partNumber),
			Body:          bytes.NewReader(payload),
			ContentLength: aws.Int64(int64(len(payload))),
		})
		if err == nil {
			return aws.ToString(out.ETag), nil
		}
		lastErr = err
		if ctx.Err() != nil || attempt == maxPartUploadAttempts {
			break
		}
		timer := time.NewTimer(time.Duration(attempt) * 25 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return "", fmt.Errorf("s3 upload part %d for %q: %w", partNumber, key, ctx.Err())
		case <-timer.C:
		}
	}
	return "", fmt.Errorf("s3 upload part %d for %q: %w", partNumber, key, lastErr)
}

func (s *S3Store) ObjectExists(ctx context.Context, key string) (bool, error) {
	_, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err == nil {
		return true, nil
	}
	if isS3NotFound(err) {
		return false, nil
	}
	return false, fmt.Errorf("s3 head object %q: %w", key, err)
}

func (s *S3Store) GetObject(ctx context.Context, key string) ([]byte, error) {
	object, err := s.OpenObject(ctx, key)
	if err != nil {
		return nil, err
	}
	defer object.Body.Close()

	content, err := io.ReadAll(object.Body)
	if err != nil {
		return nil, fmt.Errorf("read s3 object %q: %w", key, err)
	}
	return content, nil
}

func (s *S3Store) OpenObject(ctx context.Context, key string) (app.ObjectStream, error) {
	return s.OpenObjectRange(ctx, key, "")
}

func (s *S3Store) OpenObjectRange(ctx context.Context, key string, byteRange string) (app.ObjectStream, error) {
	input := &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	}
	if trimmed := strings.TrimSpace(byteRange); trimmed != "" {
		input.Range = aws.String(trimmed)
	}
	out, err := s.client.GetObject(ctx, input)
	if err != nil {
		if isS3NotFound(err) {
			return app.ObjectStream{}, app.ErrObjectNotFound
		}
		return app.ObjectStream{}, fmt.Errorf("s3 get object %q: %w", key, err)
	}
	contentType := aws.ToString(out.ContentType)
	size := int64(-1)
	if out.ContentLength != nil {
		size = *out.ContentLength
	}
	contentRange := aws.ToString(out.ContentRange)
	totalSize := size
	if parsedTotal := parseContentRangeTotal(contentRange); parsedTotal >= 0 {
		totalSize = parsedTotal
	}
	return app.ObjectStream{
		Body:         out.Body,
		Size:         size,
		TotalSize:    totalSize,
		ContentType:  contentType,
		ContentRange: contentRange,
		ETag:         aws.ToString(out.ETag),
		Partial:      contentRange != "",
	}, nil
}

func parseContentRangeTotal(contentRange string) int64 {
	slash := strings.LastIndexByte(contentRange, '/')
	if slash < 0 || slash+1 >= len(contentRange) {
		return -1
	}
	total, err := strconv.ParseInt(strings.TrimSpace(contentRange[slash+1:]), 10, 64)
	if err != nil || total < 0 {
		return -1
	}
	return total
}

func (s *S3Store) PresignGetObject(ctx context.Context, key string, contentDisposition string, contentType string, ttl time.Duration) (string, error) {
	if ttl <= 0 {
		ttl = 15 * time.Minute
	}
	input := &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	}
	if strings.TrimSpace(contentDisposition) != "" {
		input.ResponseContentDisposition = aws.String(contentDisposition)
	}
	if strings.TrimSpace(contentType) != "" {
		input.ResponseContentType = aws.String(contentType)
	}
	presigner := s3.NewPresignClient(s.client)
	presigned, err := presigner.PresignGetObject(ctx, input, s3.WithPresignExpires(ttl))
	if err != nil {
		return "", fmt.Errorf("s3 presign get object %q: %w", key, err)
	}
	return presigned.URL, nil
}

func (s *S3Store) DeleteObject(ctx context.Context, key string) error {
	if _, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	}); err != nil {
		if isS3NotFound(err) {
			return app.ErrObjectNotFound
		}
		return fmt.Errorf("s3 delete object %q: %w", key, err)
	}
	return nil
}

func (s *S3Store) Health(ctx context.Context) error {
	if _, err := s.client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(s.bucket)}); err != nil {
		return fmt.Errorf("s3 head bucket %q: %w", s.bucket, err)
	}
	return nil
}

func isS3NotFound(err error) bool {
	var noSuchKey *s3types.NoSuchKey
	if errors.As(err, &noSuchKey) {
		return true
	}
	var notFound *s3types.NotFound
	if errors.As(err, &notFound) {
		return true
	}
	var apiErr smithy.APIError
	return errors.As(err, &apiErr) && (apiErr.ErrorCode() == "NoSuchKey" || apiErr.ErrorCode() == "NotFound")
}
