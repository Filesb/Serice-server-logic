package testFunctions

import "context"

type EtcdReadTest struct {
	target int
	data   []byte
}

func NewEtcdReadTest(target int, data []byte) *EtcdReadTest {
	return &EtcdReadTest{
		target: target,
		data:   data,
	}
}

func (e EtcdReadTest) GetKey(ctx context.Context, key []byte) ([]byte, int64, error) {

	return e.data, 0, nil
}
