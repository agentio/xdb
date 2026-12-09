package xdb

import (
	"fmt"

	"go.etcd.io/bbolt"
)

type RxListOptions struct {
	Offset  int  // the number of initial elements to skip.
	Limit   int  // the number of elements to include. If zero, there's no limit.
	Reverse bool // if specified, scan in reverse.
	Start   Key  // if specified and non-nil, start the scan from this key.
}

// All list operations should use this at their core.
func rxList(rx Rx, bucket *bbolt.Bucket, options RxListOptions, fn func(k, v []byte) error) (Key, error) {
	scannedCount := 0
	appliedCount := 0
	cursor := bucket.Cursor()
	var k, v []byte
	if options.Start.value != nil && string(options.Start.value) != "" {
		k, v = cursor.Seek(options.Start.value)
		if options.Reverse {
			// Since Seek returns the first key *after* the Start value, take a step back to exclude it from reverse scans.
			k, v = cursor.Prev()
		}
	} else {
		if options.Reverse {
			k, v = cursor.Last()
		} else {
			k, v = cursor.First()
		}
	}
	for k != nil {
		if scannedCount >= options.Offset {
			err := fn(k, v)
			switch err {
			case nil:
				appliedCount++
			case ErrSkip:
				// this is not a real error, it means that k,v was ignored and shouldn't count against our limit
			default:
				return Key{}, err // any other error is a real error
			}
			if options.Limit > 0 && appliedCount == options.Limit {
				// If we've reached the limit, take one more step and return the key of the next element.
				if !options.Reverse {
					k, _ = cursor.Next()
				}
				if k == nil {
					return Done, nil
				}
				return Key{k}, nil
			}
		}
		scannedCount++
		if options.Reverse {
			k, v = cursor.Prev()
		} else {
			k, v = cursor.Next()
		}
	}
	return Done, nil
}

func RxList(rx Rx, kind Key, options RxListOptions, fn func(k, v []byte) error) (Key, error) {
	bucket := rx.boltRx.Bucket(kind.value)
	if bucket == nil {
		return Key{}, fmt.Errorf("missing bucket %s", kind)
	}
	return rxList(rx, bucket, options, fn)
}

func RxListKeys(rx Rx, kind Key, options RxListOptions) ([]Key, Key, error) {
	values := make([]Key, 0)
	cursor, err := RxList(rx, kind, options, func(k, v []byte) error {
		values = append(values, Key{k})
		return nil
	})
	return values, cursor, err
}

func RxListCollections(rx Rx, kind Key, options RxListOptions) ([]Key, Key, error) {
	values := make([]Key, 0)
	cursor, err := RxList(rx, kind, options, func(k, v []byte) error {
		// buckets have nil values (v)
		if v == nil {
			values = append(values, Key{k})
		} else {
			return ErrSkip
		}
		return nil
	})
	return values, cursor, err
}

func RxListCollection(rx Rx, kind, collection Key, options RxListOptions, fn func(k, v []byte) error) (Key, error) {
	kindBucket := rx.boltRx.Bucket(kind.value)
	if kindBucket == nil {
		return Key{}, fmt.Errorf("missing bucket %s", kind)
	}
	collectionBucket := kindBucket.Bucket(collection.value)
	if collectionBucket == nil {
		return Done, nil
	}
	return rxList(rx, collectionBucket, options, fn)
}

func RxListCollectionKeys(rx Rx, kind, collection Key, options RxListOptions) ([]Key, Key, error) {
	values := make([]Key, 0)
	cursor, err := RxListCollection(rx, kind, collection, options, func(k, v []byte) error {
		values = append(values, Key{k})
		return nil
	})
	return values, cursor, err
}
