package xdb

import (
	"fmt"
	"sync/atomic"
	"time"

	"go.etcd.io/bbolt"
	bolt "go.etcd.io/bbolt"
)

// This causes BoltDB connections to fail if the timeout expires before they become available.
const BoltBusyTimeout = 5 * time.Second

type DB struct {
	boltDb *bolt.DB
	// metrics on current activity
	txCount atomic.Int32
	rxCount atomic.Int32
	// locking a database open disables the Close() function
	lockedOpen bool
}

func NewDB(filename string) (db *DB, err error) {
	db = &DB{}
	if db.boltDb, err = bbolt.Open(filename, 0600, &bolt.Options{Timeout: BoltBusyTimeout}); err != nil {
		return nil, fmt.Errorf("%w opening %s", err, filename)
	}
	return db, nil
}

func (db *DB) SetLock(l bool) {
	db.lockedOpen = l
}

func (db *DB) Close() error {
	if db.lockedOpen {
		return nil
	}
	return db.boltDb.Close()
}

// Buckets

func (db *DB) EnsureBuckets(buckets []string) error {
	return db.boltDb.Update(func(tx *bbolt.Tx) error {
		for _, create := range buckets {
			_, err := tx.CreateBucketIfNotExists([]byte(create))
			if err != nil {
				return fmt.Errorf("create bucket: %s", err)
			}
		}
		return nil
	})
}
