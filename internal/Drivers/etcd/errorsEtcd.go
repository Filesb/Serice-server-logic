package etcd

import "errors"

var (
	ErrorSendKey = errors.New("key wasn't sent")
	ErrorGet     = errors.New("error to get a key")
	ErrorTime    = errors.New("a file was deleted")
	ErrorKey     = errors.New("key not found ")
	ErrorDelete  = errors.New("a key wasn't deleted")
	ErrorHolder  = errors.New("can' star downloading")
)
