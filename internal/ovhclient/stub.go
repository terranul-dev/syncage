package ovhclient

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"
)

var errNotImplemented = errors.New("ovhclient: not implemented")

type Config struct {
	Endpoint   string
	Region     string
	AccessKey  string
	SecretKey  string
	HTTPClient *http.Client
}

type Client struct{}

func NewClient(Config) (*Client, error) {
	return nil, errNotImplemented
}

type ListObjectsInput struct {
	Container string
	Prefix    string
	Marker    string
}

type ObjectInfo struct {
	Key          string
	Size         int64
	LastModified time.Time
	ETag         string
	StorageClass string
}

type ListObjectsOutput struct {
	Objects []ObjectInfo
}

func (c *Client) ListObjects(context.Context, ListObjectsInput) (*ListObjectsOutput, error) {
	return nil, errNotImplemented
}

type PutObjectInput struct {
	Container    string
	Key          string
	Body         io.Reader
	Size         int64
	Metadata     map[string]string
	StorageClass string
}

type PutObjectOutput struct {
	ETag string
}

func (c *Client) PutObject(context.Context, PutObjectInput) (*PutObjectOutput, error) {
	return nil, errNotImplemented
}

type InitiateMultipartUploadInput struct {
	Container string
	Key       string
	Metadata  map[string]string
}

type InitiateMultipartUploadOutput struct {
	Bucket   string
	Key      string
	UploadID string
}

func (c *Client) InitiateMultipartUpload(context.Context, InitiateMultipartUploadInput) (*InitiateMultipartUploadOutput, error) {
	return nil, errNotImplemented
}

type UploadPartInput struct {
	Container  string
	Key        string
	UploadID   string
	PartNumber int
	Body       io.Reader
	Size       int64
}

type UploadPartOutput struct {
	ETag string
}

func (c *Client) UploadPart(context.Context, UploadPartInput) (*UploadPartOutput, error) {
	return nil, errNotImplemented
}

type CompletedPart struct {
	PartNumber int
	ETag       string
}

type CompleteMultipartUploadInput struct {
	Container string
	Key       string
	UploadID  string
	Parts     []CompletedPart
}

type CompleteMultipartUploadOutput struct {
	ETag string
}

func (c *Client) CompleteMultipartUpload(context.Context, CompleteMultipartUploadInput) (*CompleteMultipartUploadOutput, error) {
	return nil, errNotImplemented
}

type HeadObjectInput struct {
	Container string
	Key       string
}

type HeadObjectOutput struct {
	Key          string
	Size         int64
	ETag         string
	LastModified time.Time
	Metadata     map[string]string
	StorageClass string
}

func (c *Client) HeadObject(context.Context, HeadObjectInput) (*HeadObjectOutput, error) {
	return nil, errNotImplemented
}

type ColdTierMode string

const (
	ColdTierCopy ColdTierMode = "copy"
	ColdTierMove ColdTierMode = "move"
)

type ChangeStorageClassInput struct {
	Container       string
	Key             string
	SourceContainer string
	StorageClass    string
	Mode            ColdTierMode
}

type ChangeStorageClassOutput struct{}

func (c *Client) ChangeStorageClass(context.Context, ChangeStorageClassInput) (*ChangeStorageClassOutput, error) {
	return nil, errNotImplemented
}
