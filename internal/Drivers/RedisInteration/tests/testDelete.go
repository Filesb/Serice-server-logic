package tests

import (
	"Kaban/internal/Drivers/RedisInteration"
	"context"
)

type RedisDeleteTest struct {
	errorMethods [1]bool
}

func NewRedisDeleteTest(methods ...int) *RedisDeleteTest {
	r := &RedisDeleteTest{}
	setErrorMethods(r.errorMethods[:], methods)
	return r
}

func (r RedisDeleteTest) DeleteFileInfo(s string, ctx context.Context) error {
	if r.errorMethods[0] {
		return RedisInteration.ErrorDeleteInfo
	}
	return nil
}
