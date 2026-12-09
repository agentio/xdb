package xdb

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBasics(t *testing.T) {
	dir, err := os.MkdirTemp("", "xdb")
	defer os.RemoveAll(dir)
	tmpfile := filepath.Join(dir, "test-basics.db")
	db, err := NewDB(tmpfile)
	if err != nil {
		t.Fatalf("failed to create database: %s", err)
	}
	defer db.Close()
	bucketName := "letters"
	bucketKey := StringKey(bucketName)
	letters := []string{"a", "b", "c"}
	err = db.EnsureBuckets([]string{bucketName})
	if err != nil {
		t.Fatalf("failed to create buckets: %s", err)
	}
	// First, write some letters.
	{
		tx, err := db.BeginTx("populate database")
		if err != nil {
			t.Fatalf("failed to create transaction: %s", err)
		}
		for _, letter := range letters {
			TxSaveString(tx, bucketKey, StringKey(letter), letter, TxSaveOptions{})
		}
		db.EndTx(tx)
	}
	// Verify that they can be read.
	{
		rx, err := db.BeginRx("read database")
		if err != nil {
			t.Fatalf("failed to create transaction: %s", err)
		}
		for _, letter := range letters {
			value, err := RxGetString(rx, bucketKey, StringKey(letter))
			if err != nil {
				t.Errorf("read error %s", err)
			}
			if value != letter {
				t.Errorf("unexpected value %s, wanted %s", value, letter)
			}
		}
		db.EndRx(rx)
	}
	// Delete one.
	{
		tx, err := db.BeginTx("delete from database")
		if err != nil {
			t.Fatalf("error deleting from database: %s", err)
		}
		key := StringKey("a")
		if err = TxDeleteEntry(tx, bucketKey, key); err != nil {
			t.Fatalf("error deleting from database: %s", err)
		}
		db.EndTx(tx)
	}
	// Verify that it is gone.
	{
		rx, err := db.BeginRx("read database after deletion")
		if err != nil {
			t.Fatalf("error reading to database: %s", err)
		}
		key := StringKey("a")
		value, err := RxGetString(rx, bucketKey, key)
		if err != nil {
			t.Errorf("error reading: %s", err)
		}
		if value != "" {
			t.Errorf("expected '', got %s", value)
		}
		db.EndRx(rx)
	}
	// Verify the count of entries
	{
		rx, err := db.BeginRx("count entries")
		if err != nil {
			t.Fatalf("error reading to database: %s", err)
		}
		count := RxCountEntries(rx, bucketKey)
		if count != 2 {
			t.Errorf("expected 2, got %d", count)
		}
		db.EndRx(rx)
	}
}

func TestListing(t *testing.T) {
	dir, err := os.MkdirTemp("", "xdb")
	defer os.RemoveAll(dir)
	tmpfile := filepath.Join(dir, "test-listing.db")
	db, err := NewDB(tmpfile)
	if err != nil {
		t.Fatalf("failed to create database: %s", err)
	}
	bucketKey := StringKey("numbers")
	{
		tx, err := db.BeginTx("populate database")
		for i := range uint64(100) {
			key := Uint64Key(i)
			value := fmt.Appendf(nil, "%d", i)
			err = TxSaveBytes(tx, bucketKey, key, value, TxSaveOptions{CreateBucket: true})
			if err != nil {
				t.Fatalf("error writing to database: %s", err)
			}
		}
		db.EndTx(tx)
	}
	{
		rx, err := db.BeginRx("list database")
		if err != nil {
			t.Fatalf("error listing database: %s", err)
		}
		// first test a basic listing of everything
		{
			keys, cursor, err := RxListKeys(rx, bucketKey, RxListOptions{})
			if err != nil {
				t.Errorf("error listing keys %s", err)
			}
			if !cursor.IsDone() {
				t.Errorf("cursor should be done")
			}
			if len(keys) != 100 {
				t.Errorf("we expected 100 keys and got %d", len(keys))
			}
		}
		// scan forwards and backwards, testing offsets
		for reverse := 0; reverse < 2; reverse++ {
			var keys []Key
			var cursor Key
			keys, cursor, err = RxListKeys(rx, bucketKey, RxListOptions{
				Start:   cursor,
				Reverse: reverse == 1,
				Offset:  34,
			})
			if len(keys) != 66 {
				t.Errorf("error, scan with offset returned %d, expected 66", len(keys))
			}
		}
		// scan forwards then backwards, testing cursors
		for reverse := 0; reverse < 2; reverse++ {
			// scan with a variety of step sizes
			for step := 1; step < 110; step = step + 7 {
				count := 0
				var cursor Key
				for !cursor.IsDone() {
					var keys []Key
					keys, cursor, err = RxListKeys(rx, bucketKey, RxListOptions{
						Start:   cursor,
						Reverse: reverse == 1,
						Limit:   step,
					})
					if err != nil {
						t.Errorf("error listing keys %s", err)
					}
					count += len(keys)
				}
				if count != 100 {
					t.Errorf("count failed at step size %d, got %d", step, count)
				}
			}
		}
		db.EndRx(rx)
	}

	defer db.Close()
}

func TestEnsureBuckets(t *testing.T) {
	dir, err := os.MkdirTemp("", "xdb")
	defer os.RemoveAll(dir)
	tmpfile := filepath.Join(dir, "test-ensurebuckets.db")
	db, err := NewDB(tmpfile)
	if err != nil {
		t.Fatalf("failed to create database: %s", err)
	}
	defer db.Close()
	bucketNames := []string{"a", "b", "c", "d", "e", "f"}
	err = db.EnsureBuckets(bucketNames)
	if err != nil {
		t.Fatalf("failed to create buckets %s", err)
	}
	rx, err := db.BeginRx("get bucket names")
	keys := RxBucketKeys(rx)
	if len(keys) != len(bucketNames) {
		t.Errorf("failed to create all buckets")
	}
	db.EndRx(rx)
}

func TestDeleteEntries(t *testing.T) {
	dir, err := os.MkdirTemp("", "xdb")
	defer os.RemoveAll(dir)
	tmpfile := filepath.Join(dir, "test-deleteentries.db")
	db, err := NewDB(tmpfile)
	if err != nil {
		t.Fatalf("failed to create database: %s", err)
	}
	bucketKey := StringKey("numbers")
	{
		tx, err := db.BeginTx("populate database")
		if err != nil {
			t.Fatalf("failed to create transaction: %s", err)
		}
		for i := range uint64(100) {
			key := Uint64Key(i)
			value := fmt.Appendf(nil, "%d", i)
			err = TxSaveBytes(tx, bucketKey, key, value, TxSaveOptions{CreateBucket: true})
			if err != nil {
				t.Fatalf("error writing to database: %s", err)
			}
		}
		db.EndTx(tx)
	}

	{
		tx, err := db.BeginTx("delete entries after an offset")
		if err != nil {
			t.Fatalf("failed to create transaction: %s", err)
		}
		err = TxDeleteEntriesPastOffset(tx, bucketKey, 33)
		if err != nil {
			t.Fatalf("failed to delete %s", err)
		}
		db.EndTx(tx)
	}
	{
		rx, err := db.BeginRx("check count from delete entries after an offset")
		if err != nil {
			t.Fatalf("failed to create transaction: %s", err)
		}
		count := RxCountEntries(rx, bucketKey)
		if count != 33 {
			t.Errorf("unexpected entry count after deletion: %d", count)
		}
		db.EndRx(rx)
	}

	var keys []Key
	{
		rx, err := db.BeginRx("get the first n entries")
		if err != nil {
			t.Fatalf("failed to create transaction: %s", err)
		}
		keys, _, err = RxListKeys(rx, bucketKey, RxListOptions{Limit: 10})
		db.EndRx(rx)
	}
	{
		tx, err := db.BeginTx("delete entries")
		if err != nil {
			t.Fatalf("failed to create transaction: %s", err)
		}
		err = TxDeleteEntries(tx, bucketKey, keys)
		if err != nil {
			t.Fatalf("failed to delete %s", err)
		}
		db.EndTx(tx)
	}
	{
		rx, err := db.BeginRx("check count from delete entries")
		if err != nil {
			t.Fatalf("failed to create transaction: %s", err)
		}
		count := RxCountEntries(rx, bucketKey)
		if count != 23 {
			t.Errorf("unexpected entry count after deletion: %d", count)
		}
		db.EndRx(rx)
	}
}
