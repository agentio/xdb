package xdb

import (
	"errors"
	"log"

	"go.etcd.io/bbolt"
)

// Read-write transactions

func (db *DB) CountTx() int32 {
	return db.txCount.Load()
}

func (db *DB) BeginTx(label string) (Tx, error) {
	if db == nil {
		return Tx{}, errors.New("database is not initialized")
	}
	var tx Tx
	var err error
	tx.boltTx, err = db.boltDb.Begin(true)
	if err != nil {
		return tx, err
	}
	tx.db = db
	db.txCount.Add(1)
	return tx, nil
}

func (db *DB) EndTx(tx Tx) {
	if tx.boltTx == nil {
		return
	}
	err := tx.boltTx.Commit()
	if err != nil {
		log.Printf("error writing to database: %s", err)
	}
	db.txCount.Add(-1)
}

// Read-only transactions

func (db *DB) CountRx() int32 {
	return db.rxCount.Load()
}

func (db *DB) BeginRx(label string) (Rx, error) {
	if db == nil {
		return Rx{}, errors.New("database is not initialized")
	}
	var rx Rx
	var err error
	rx.boltRx, err = db.boltDb.Begin(false)
	if err != nil {
		return rx, err
	}
	rx.db = db
	db.rxCount.Add(1)
	return rx, nil
}

func (db *DB) EndRx(rx Rx) {
	if rx.boltRx == nil {
		return
	}
	err := rx.boltRx.Rollback()
	if err != nil {
		log.Printf("error closing read transaction: %s", err)
	}
	db.rxCount.Add(-1)
}

// Transaction wrappers

func (db *DB) Update(f func(tx Tx) error) error {
	return db.boltDb.Update(func(boltTx *bbolt.Tx) error {
		return f(Tx{
			boltTx: boltTx,
			db:     db,
		})
	})
}

func (db *DB) View(f func(rx Rx) error) error {
	return db.boltDb.View(func(boltRx *bbolt.Tx) error {
		return f(Rx{
			boltRx: boltRx,
			db:     db,
		})
	})
}
