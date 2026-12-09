package tests

import (
	"Kaban/internal/Drivers/RedisInteration"
	"context"
	"crypto/rand"
	"encoding/json"
	"time"

	"Kaban/internal/DomainLevel"
)

const testFileInfoTTL = 6 * time.Minute

type RedisReadTest struct {
	errorMethods [2]bool
}

func NewRedisReadTest(methods ...int) *RedisReadTest {
	r := &RedisReadTest{}
	setErrorMethods(r.errorMethods[:], methods)
	return r
}

func (r RedisReadTest) GetKey(ctx context.Context) ([]byte, error) {
	if r.errorMethods[0] {
		return nil, RedisInteration.ErrorRead
	}
	d, _ := json.Marshal([]byte(rand.Text()))
	return d, nil
}

func (r RedisReadTest) GetFileInfo(ctx context.Context, Key []byte) ([]byte, float64, error) {
	if r.errorMethods[1] {
		return nil, 0, RedisInteration.ErrorFindFileInfo
	}
	d, _ := json.Marshal([]byte(rand.Text()))

	return d, testFileInfoTTL.Seconds(), nil
}

type RedisTestIO struct {
	errorMethods [4]bool
	d            []byte
	ttl          float64
}

func (r *RedisTestIO) ContinueTimer(InfoName []byte, TTL float64) error {
	if r.errorMethods[0] {
		return RedisInteration.ErrorWrite
	}
	r.ttl = TTL
	return nil
}

// NewRedisTestIO accepts method numbers to fail: 0 for ContinueTimer, 1 for WriteData, 2 for GetKey, 3 for GetFileInfo.
func NewRedisTestIO(methods ...int) *RedisTestIO {
	r := &RedisTestIO{}
	setErrorMethods(r.errorMethods[:], methods)
	return r
}

func (r *RedisTestIO) WriteData(data DomainLevel.WriteDataIncomeData) error {
	if r.errorMethods[1] {
		return RedisInteration.ErrorWrite
	}
	r.d = data.Info
	r.ttl = testFileInfoTTL.Seconds()
	return nil
}

func (r *RedisTestIO) GetKey(ctx context.Context) ([]byte, error) {
	if r.errorMethods[2] {
		return nil, RedisInteration.ErrorRead
	}
	return nil, nil
}

func (r *RedisTestIO) GetFileInfo(ctx context.Context, Key []byte) ([]byte, float64, error) {
	if r.errorMethods[3] {
		return nil, 0, RedisInteration.ErrorFindFileInfo
	}
	ttl := r.ttl
	r.ttl += (10 * time.Minute).Seconds()
	return r.d, ttl, nil
}

type RedisTestDownloadEncrypt struct {
	errorMethods [2]bool
	d            []byte
}

// NewRedisTestDownloadEncrypt accepts method numbers to fail: 0 for GetKey, 1 for GetFileInfo.
func NewRedisTestDownloadEncrypt(d []byte, methods ...int) *RedisTestDownloadEncrypt {
	r := &RedisTestDownloadEncrypt{d: d}
	setErrorMethods(r.errorMethods[:], methods)
	return r
}

func (r *RedisTestDownloadEncrypt) GetKey(ctx context.Context) ([]byte, error) {
	if r.errorMethods[0] {
		return nil, RedisInteration.ErrorRead
	}
	return nil, nil
}

func (r *RedisTestDownloadEncrypt) GetFileInfo(ctx context.Context, Key []byte) ([]byte, float64, error) {
	if r.errorMethods[1] {
		return nil, 0, RedisInteration.ErrorFindFileInfo
	}
	return r.d, testFileInfoTTL.Seconds(), nil
}
