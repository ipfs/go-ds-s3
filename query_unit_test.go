package s3ds

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/request"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/aws/aws-sdk-go/service/s3/s3iface"
	dsq "github.com/ipfs/go-datastore/query"
)

type mockListS3 struct {
	s3iface.S3API
	out *s3.ListObjectsV2Output
}

func (m *mockListS3) ListObjectsV2WithContext(ctx aws.Context, input *s3.ListObjectsV2Input, opts ...request.Option) (*s3.ListObjectsV2Output, error) {
	return m.out, nil
}

func TestQueryAllowsEmptyNonNilOrdersAndFilters(t *testing.T) {
	bucket := &S3Bucket{
		Config: Config{Bucket: "test-bucket"},
		S3: &mockListS3{
			out: &s3.ListObjectsV2Output{
				IsTruncated: aws.Bool(false),
				Contents:    []*s3.Object{{Key: aws.String("a"), Size: aws.Int64(1)}},
			},
		},
	}

	res, err := bucket.Query(context.Background(), dsq.Query{
		KeysOnly: true,
		Orders:   []dsq.Order{},
		Filters:  []dsq.Filter{},
	})
	if err != nil {
		t.Fatalf("Query failed with empty non-nil Orders/Filters: %v", err)
	}
	entries, err := res.Rest()
	if err != nil {
		t.Fatalf("Rest failed: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
}

func TestQueryTruncatedNilContinuationTokenDoesNotPanic(t *testing.T) {
	bucket := &S3Bucket{
		Config: Config{Bucket: "test-bucket"},
		S3: &mockListS3{
			out: &s3.ListObjectsV2Output{
				IsTruncated:           aws.Bool(true),
				NextContinuationToken: nil,
				Contents:              nil,
			},
		},
	}

	res, err := bucket.Query(context.Background(), dsq.Query{KeysOnly: true})
	if err != nil {
		t.Fatalf("Query failed: %v", err)
	}
	_, _ = res.Rest()
}
