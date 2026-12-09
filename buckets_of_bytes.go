package xdb

import (
	"fmt"

	"go.etcd.io/bbolt"
)

type TxSaveOptions struct {
	CreateBucket bool
}

func TxSaveBytes(tx Tx, kind, id Key, value []byte, options TxSaveOptions) error {
	var bucket *bbolt.Bucket
	var err error
	if options.CreateBucket {
		bucket, err = tx.boltTx.CreateBucketIfNotExists(kind.value)
		if err != nil {
			return err
		}
	} else {
		bucket = tx.boltTx.Bucket([]byte(kind.value))
	}
	if bucket == nil {
		return fmt.Errorf("missing bucket %s", kind)
	}
	return bucket.Put(id.value, value)
}

func RxGetBytes(rx Rx, kind, id Key) ([]byte, error) {
	bucket := rx.boltRx.Bucket(kind.value)
	if bucket == nil {
		return nil, nil
	}
	return bucket.Get(id.value), nil
}

func RxListBytes(rx Rx, kind Key, options RxListOptions) ([]Key, [][]byte, Key, error) {
	keys := []Key{}
	values := [][]byte{}
	cursor, err := RxList(rx, kind, options, func(k, v []byte) error {
		keys = append(keys, Key{k})
		values = append(values, v)
		return nil
	})
	return keys, values, cursor, err
}

////

func TxSaveCollectionBytes(tx Tx, kind, collection, id Key, value []byte, options TxSaveOptions) error {
	var err error
	var kindBucket *bbolt.Bucket
	if options.CreateBucket {
		kindBucket, err = tx.boltTx.CreateBucketIfNotExists(kind.value)
		if err != nil {
			return err
		}
	} else {
		kindBucket = tx.boltTx.Bucket([]byte(kind.value))
	}
	if kindBucket == nil {
		return fmt.Errorf("missing bucket %s", kind)
	}
	var collectionBucket *bbolt.Bucket
	if options.CreateBucket {
		collectionBucket, err = kindBucket.CreateBucketIfNotExists(collection.value)
		if err != nil {
			return err
		}
	} else {
		collectionBucket = kindBucket.Bucket([]byte(collection.value))
	}
	if collectionBucket == nil {
		return fmt.Errorf("missing collection %s", collection)
	}
	return collectionBucket.Put(id.value, value)
}

func RxGetCollectionBytes(rx Rx, kind, collection, id Key) ([]byte, error) {
	kindBucket := rx.boltRx.Bucket(kind.value)
	if kindBucket == nil {
		return nil, fmt.Errorf("missing bucket %s", kind)
	}
	collectionBucket := kindBucket.Bucket(collection.value)
	if collectionBucket == nil {
		return nil, fmt.Errorf("missing collection %s", collection)
	}
	return collectionBucket.Get(id.value), nil
}

func RxListCollectionBytes(rx Rx, kind Key, collection, options RxListOptions) ([]Key, [][]byte, Key, error) {
	keys := []Key{}
	values := [][]byte{}
	cursor, err := RxList(rx, kind, options, func(k, v []byte) error {
		keys = append(keys, Key{k})
		values = append(values, v)
		return nil
	})
	return keys, values, cursor, err
}
