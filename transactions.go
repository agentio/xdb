package xdb

import (
	bolt "go.etcd.io/bbolt"
)

// Tx represents read-write transactions
type Tx struct {
	boltTx *bolt.Tx
	db     *DB
}

func (tx Tx) Rx() Rx {
	return Rx{
		boltRx: tx.boltTx,
	}
}

func (tx Tx) IsClosed() bool {
	return tx.boltTx.DB() == nil
}

// TODO: abstraction leak
func (tx Tx) LeakedBoltTx() *bolt.Tx {
	return tx.boltTx
}

// Rx represents read-only transactions
type Rx struct {
	boltRx *bolt.Tx
	db     *DB
}

func (rx Rx) IsClosed() bool {
	return rx.boltRx.DB() == nil
}

// TODO: abstraction leak
func (rx Rx) LeakedBoltRx() *bolt.Tx {
	return rx.boltRx
}
