package tests

import (
	"Kaban/internal/DomainLevel"
	"errors"
)

type RedisWriteTest struct {
	errorMethods [2]bool
}

// NewRedisWriteTest accepts method numbers to fail: 0 for ContinueTimer, 1 for WriteData.
func NewRedisWriteTest(methods ...int) *RedisWriteTest {
	r := &RedisWriteTest{}
	setErrorMethods(r.errorMethods[:], methods)
	return r
}

func (r RedisWriteTest) ContinueTimer(infoName []byte, ttl float64) error {
	if r.errorMethods[0] {
		return errors.New("test")
	}
	return nil
}

func (r RedisWriteTest) WriteData(data DomainLevel.WriteDataIncomeData) error {
	if r.errorMethods[1] {
		return errors.New("error")
	}
	return nil
}
