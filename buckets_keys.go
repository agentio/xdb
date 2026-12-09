package xdb

import (
	"fmt"

	"go.etcd.io/bbolt"
)

func RxBucketKeys(rx Rx) []Key {
	var keys []Key
	rx.boltRx.ForEach(func(name []byte, b *bbolt.Bucket) error {
		keys = append(keys, Key{name})
		return nil
	})
	return keys
}

func RxFirstKey(rx Rx, kind Key) (Key, error) {
	bucket := rx.boltRx.Bucket(kind.value)
	if bucket == nil {
		return Key{}, fmt.Errorf("missing bucket %s", kind)
	}
	k, _ := bucket.Cursor().First()
	return Key{k}, nil
}

func RxLastKey(rx Rx, kind Key) (Key, error) {
	bucket := rx.boltRx.Bucket(kind.value)
	if bucket == nil {
		return Key{}, fmt.Errorf("missing bucket %s", kind)
	}
	k, _ := bucket.Cursor().Last()
	return Key{k}, nil
}
