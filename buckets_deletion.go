package xdb

import (
	"fmt"
	"strings"
)

func TxDeleteEntry(tx Tx, kind, id Key) error {
	bucket := tx.boltTx.Bucket(kind.value)
	if bucket == nil {
		return fmt.Errorf("missing bucket %s", kind)
	}
	return bucket.Delete(id.value)
}

func TxDeleteCollectionEntry(tx Tx, kind, collection, id Key) error {
	bucket := tx.boltTx.Bucket(kind.value)
	if bucket == nil {
		return fmt.Errorf("missing bucket %s", kind)
	}
	collectionBucket := bucket.Bucket(collection.value)
	if collectionBucket == nil {
		return fmt.Errorf("missing bucket %s", kind)
	}
	return collectionBucket.Delete(id.value)
}

func TxDeleteEntries(tx Tx, kind Key, ids []Key) error {
	bucket := tx.boltTx.Bucket(kind.value)
	if bucket == nil {
		return fmt.Errorf("missing bucket %s", kind)
	}
	for _, id := range ids {
		if err := bucket.Delete(id.value); err != nil {
			return err
		}
	}
	return nil
}

func TxDeleteAllEntries(tx Tx, kind Key) error {
	err := tx.boltTx.DeleteBucket(kind.value)
	if err != nil {
		return err
	}
	_, err = tx.boltTx.CreateBucket(kind.value)
	return err
}

func TxDeleteEntriesPastOffset(tx Tx, kind Key, offset int) error {
	bucket := tx.boltTx.Bucket(kind.value)
	if bucket == nil {
		return fmt.Errorf("missing bucket %s", kind)
	}
	count := 0
	pruned := 0
	cursor := bucket.Cursor()
	for k, _ := cursor.Last(); k != nil; k, _ = cursor.Prev() {
		if count >= offset {
			bucket.Delete(k)
			pruned++
		}
		count++
	}
	return nil
}

// collections must use string keys
func TxDeleteUnusedEntries(tx Tx, kind Key, usedKeys map[string]bool) error {
	bucket := tx.boltTx.Bucket(kind.value)
	if bucket == nil {
		return fmt.Errorf("missing bucket %s", kind)
	}
	var unusedKeys []Key
	c := bucket.Cursor()
	for k, _ := c.First(); k != nil; k, _ = c.Next() {
		s := string(k)
		if !usedKeys[s] {
			unusedKeys = append(unusedKeys, StringKey(s))
		}
	}
	for _, k := range unusedKeys {
		if err := bucket.Delete(k.value); err != nil {
			return err
		}
	}
	return nil
}

// collections must use string keys
func TxDeleteEntriesWithKeyPrefix(tx Tx, kind Key, prefix string) error {
	bucket := tx.boltTx.Bucket(kind.value)
	if bucket == nil {
		return fmt.Errorf("missing bucket %s", kind)
	}
	var keysToDelete []Key
	c := bucket.Cursor()
	for k, _ := c.Seek([]byte(prefix)); k != nil; k, _ = c.Next() {
		s := string(k)
		if strings.HasPrefix(s, prefix) {
			keysToDelete = append(keysToDelete, StringKey(s))
		} else {
			break
		}
	}
	for _, k := range keysToDelete {
		if err := bucket.Delete(k.value); err != nil {
			return err
		}
	}
	return nil
}
