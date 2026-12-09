package xdb

import (
	"fmt"
)

func RxCountEntries(rx Rx, kind Key) int {
	if rx.boltRx == nil {
		return 0
	}
	bucket := rx.boltRx.Bucket(kind.value)
	if bucket == nil {
		return 0
	}
	var count int
	err := bucket.ForEach(func(k, v []byte) error {
		count++
		return nil
	})
	if err != nil {
		return 0
	}
	return count
}

func RxCountChildEntries(rx Rx, kind Key, child Key) int {
	if rx.boltRx == nil {
		return 0
	}
	bucket := rx.boltRx.Bucket(kind.value)
	if bucket == nil {
		return 0
	}
	childBucket := bucket.Bucket(child.value)
	if childBucket == nil {
		return 0
	}
	var count int
	err := childBucket.ForEach(func(k, v []byte) error {
		count++
		return nil
	})
	if err != nil {
		return 0
	}
	return count
}

// collections must use string keys
func RxCountUnusedEntries(rx Rx, kind Key, usedKeys map[string]bool) (int, error) {
	bucket := rx.boltRx.Bucket(kind.value)
	if bucket == nil {
		return 0, fmt.Errorf("missing bucket %s", kind)
	}
	var unusedKeys []Key
	c := bucket.Cursor()
	for k, _ := c.First(); k != nil; k, _ = c.Next() {
		s := string(k)
		if !usedKeys[s] {
			unusedKeys = append(unusedKeys, StringKey(s))
		}
	}
	return len(unusedKeys), nil
}
