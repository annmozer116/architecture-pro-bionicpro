package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// S3Config is minimal config for S3/MinIO client (matches config.S3Config shape).
type S3Config struct {
	Endpoint        string
	Bucket          string
	AccessKey       string
	SecretKey       string
	CDNBaseURL      string
	ReportLinkSalt  string
}

// S3Service handles report file storage and masked link generation.
type S3Service struct {
	client *minio.Client
	cfg    S3Config
}

// NewS3Service creates an S3/MinIO client for report storage.
func NewS3Service(cfg S3Config) (*S3Service, error) {
	useSSL := strings.HasPrefix(strings.ToLower(cfg.Endpoint), "https://")
	endpoint := strings.TrimPrefix(cfg.Endpoint, "https://")
	endpoint = strings.TrimPrefix(endpoint, "http://")
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("minio client: %w", err)
	}
	return &S3Service{client: client, cfg: cfg}, nil
}

// ReportFileKey returns the object key for a report: first 32 chars of SHA256(user_id + params + salt).
// params should be a canonical string e.g. "start_date=YYYY-MM-DD&end_date=YYYY-MM-DD".
func ReportFileKey(userID, reportParams, salt string) string {
	h := sha256.Sum256([]byte(userID + reportParams + salt))
	return hex.EncodeToString(h[:])[:32]
}

// ReportObjectKey returns the object key (hash.json) for the given user and report params using configured salt.
func (s *S3Service) ReportObjectKey(userID, startDateStr, endDateStr string) string {
	params := "start_date=" + startDateStr + "&end_date=" + endDateStr
	return ReportFileKey(userID, params, s.cfg.ReportLinkSalt) + ".json"
}

// Exists returns true if the object exists in the bucket.
func (s *S3Service) Exists(ctx context.Context, objectKey string) (bool, error) {
	_, err := s.client.StatObject(ctx, s.cfg.Bucket, objectKey, minio.StatObjectOptions{})
	if err != nil {
		if errResp := minio.ToErrorResponse(err); errResp.Code == "NoSuchKey" {
			return false, nil
		}
		if strings.Contains(err.Error(), "does not exist") || strings.Contains(err.Error(), "Not Found") {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// PutJSON uploads body as object with Content-Type application/json.
func (s *S3Service) PutJSON(ctx context.Context, objectKey string, body []byte) error {
	_, err := s.client.PutObject(ctx, s.cfg.Bucket, objectKey, bytes.NewReader(body), int64(len(body)), minio.PutObjectOptions{
		ContentType: "application/json",
	})
	return err
}

// CDNURL returns the public URL for the object via the CDN (no query params).
func (s *S3Service) CDNURL(objectKey string) string {
	base := strings.TrimSuffix(s.cfg.CDNBaseURL, "/")
	return fmt.Sprintf("%s/%s/%s", base, s.cfg.Bucket, objectKey)
}

// EnsureBucket creates the bucket if it does not exist.
func (s *S3Service) EnsureBucket(ctx context.Context) error {
	ok, err := s.client.BucketExists(ctx, s.cfg.Bucket)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	return s.client.MakeBucket(ctx, s.cfg.Bucket, minio.MakeBucketOptions{})
}

// GetObject returns the object body (for optional use).
func (s *S3Service) GetObject(ctx context.Context, objectKey string) ([]byte, error) {
	o, err := s.client.GetObject(ctx, s.cfg.Bucket, objectKey, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	defer o.Close()
	return io.ReadAll(o)
}
