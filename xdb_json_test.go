package xdb

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type Sample struct {
	A uint64 `json:"a"`
	B string `json:"b"`
}

func (s Sample) Key() Key {
	return Uint64Key(s.A)
}

func TestJsonBuckets(t *testing.T) {
	dir, err := os.MkdirTemp("", "xdb")
	defer os.RemoveAll(dir)
	tmpfile := filepath.Join(dir, "test-json.db")
	db, err := NewDB(tmpfile)
	if err != nil {
		t.Fatalf("failed to create database: %s", err)
	}
	defer db.Close()
	bucketName := "any"
	bucketKey := StringKey(bucketName)
	{
		tx, err := db.BeginTx("save json")
		if err != nil {
			t.Fatalf("failed to create transaction: %s", err)
		}
		for i := range uint64(10) {
			message := &Sample{
				A: i,
				B: fmt.Sprintf("entry %d", i),
			}
			err = TxSaveJson(tx, bucketKey, message.Key(), message, TxSaveOptions{CreateBucket: true})
			if err != nil {
				t.Fatalf("error writing to database: %s", err)
			}
		}
		db.EndTx(tx)
	}
	{
		rx, err := db.BeginRx("get json")
		if err != nil {
			t.Fatalf("failed to create transaction: %s", err)
		}
		for i := range uint64(10) {
			key := Uint64Key(i)
			message, err := RxGetJson[Sample](rx, bucketKey, key)
			if err != nil {
				t.Fatalf("error writing to database: %s", err)
			}
			if string(message.B) != fmt.Sprintf("entry %d", i) {
				t.Errorf("unexpected value for item %d: %s", i, string(message.B))
			}
		}
		db.EndRx(rx)
	}
	{
		rx, err := db.BeginRx("list messages")
		if err != nil {
			t.Fatalf("failed to create transaction: %s", err)
		}
		_, messages, _, err := RxListJson[Sample](rx, bucketKey, RxListOptions{})
		for i, message := range messages {
			if string(message.B) != fmt.Sprintf("entry %d", i) {
				t.Errorf("unexpected value for item %d: %s", i, string(message.B))
			}
		}
		db.EndRx(rx)
	}
}
