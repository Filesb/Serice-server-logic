package s3Repo

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type Connection struct {
	bucket    string
	client    *s3.Client
	transport *http.Transport
}

func (c *Connection) CloseIdleConnections() {
	c.transport.CloseIdleConnections()
}

const ErrorS3Credentials = "the key wasn't created"
const ErrorConnectS3 = "can't connect to a s3 server"
const ErrorBucket = "a bucket wasn't created"

func GenerateS3() (*Connection, error) {
	bucket := os.Getenv("BUCKET")
	if bucket == "" {
		slog.Error("GenerateS3: a bucket is empty")
		return nil, errors.New(ErrorBucket)
	}
	accessKey := os.Getenv("Access_Key")
	secretKey := os.Getenv("Secret_key")
	tr := &http.Transport{
		MaxIdleConns:        200,
		MaxIdleConnsPerHost: 300,
		MaxConnsPerHost:     300,
	}
	if accessKey == "" || secretKey == "" {
		slog.Error("EstablishS3: error either a secret key or an access key wasn't created")
		return nil, errors.New(ErrorS3Credentials)
	}
	cfg, err := config.LoadDefaultConfig(context.Background(),
		config.WithHTTPClient(&http.Client{Transport: tr}),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(accessKey, secretKey, "")),
		config.WithRetryMaxAttempts(6),
		config.WithRetryMode("adaptive"),
		config.WithBaseEndpoint(os.Getenv("end")),
		config.WithRegion("ru-1"))

	if err != nil {
		slog.Error("EstablishS3:error to establish connect", "ERROR", err)
		return nil, errors.New(ErrorConnectS3)
	}
	return &Connection{bucket: bucket, client: s3.NewFromConfig(cfg), transport: tr}, nil
}
