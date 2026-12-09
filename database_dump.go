package xdb

import (
	"compress/gzip"
	"io"

	"go.etcd.io/bbolt"
)

func (db *DB) Dump(w io.Writer) error {
	zw := gzip.NewWriter(w)
	return db.boltDb.View(func(tx *bbolt.Tx) error {
		_, err := tx.WriteTo(zw)
		if err != nil {
			return err
		}
		return zw.Close()
	})
}
