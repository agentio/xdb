package xdb

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"google.golang.org/protobuf/types/known/anypb"
)

func TestMessageBuckets(t *testing.T) {
	dir, err := os.MkdirTemp("", "xdb")
	defer os.RemoveAll(dir)
	tmpfile := filepath.Join(dir, "test-messsages.db")
	db, err := NewDB(tmpfile)
	if err != nil {
		t.Fatalf("failed to create database: %s", err)
	}
	defer db.Close()
	bucketName := "any"
	bucketKey := StringKey(bucketName)
	{
		tx, err := db.BeginTx("save messages")
		if err != nil {
			t.Fatalf("failed to create transaction: %s", err)
		}
		for i := range uint64(10) {
			key := Uint64Key(i)
			value := fmt.Appendf(nil, "%d", i)
			message := &anypb.Any{
				Value: []byte(value),
			}
			err = TxSaveMessage(tx, bucketKey, key, message, TxSaveOptions{CreateBucket: true})
			if err != nil {
				t.Fatalf("error writing to database: %s", err)
			}
		}
		db.EndTx(tx)
	}
	{
		rx, err := db.BeginRx("get messages")
		if err != nil {
			t.Fatalf("failed to create transaction: %s", err)
		}
		for i := range uint64(10) {
			key := Uint64Key(i)
			expected := fmt.Sprintf("%d", i)
			message, err := RxGetMessage[anypb.Any](rx, bucketKey, key)
			if err != nil {
				t.Fatalf("error writing to database: %s", err)
			}
			if string(message.Value) != expected {
				t.Errorf("unexpected value for item %d: %s (%s)", i, string(message.Value), expected)
			}
		}
		db.EndRx(rx)
	}
	{
		rx, err := db.BeginRx("list messages")
		if err != nil {
			t.Fatalf("failed to create transaction: %s", err)
		}
		keys, messages, _, err := RxListMessages[anypb.Any](rx, bucketKey, RxListOptions{})
		if len(keys) != len(messages) {
			t.Errorf("keys and messages lengths don't match (%d != %d)", len(keys), len(messages))
		}
		for i, key := range keys {
			if key.Uint64() != uint64(i) {
				t.Errorf("unexpected value for key %d: %d (%d)", i, key.Uint64(), i)
			}
		}
		for i, message := range messages {
			expected := fmt.Sprintf("%d", i)
			if string(message.Value) != expected {
				t.Errorf("unexpected value for item %d: %s (%s)", i, string(message.Value), expected)
			}
		}
		db.EndRx(rx)
	}
}
