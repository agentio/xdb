package xdb

import (
	"encoding/binary"
	"encoding/hex"
)

const done = 0xffffffffffffffff

type Key struct {
	value []byte
}

var Done = Uint64Key(done)

func (k Key) HexValue() string {
	return hex.EncodeToString(k.value)
}

func (k Key) IsNull() bool {
	return k.value == nil
}

func (k Key) IsDone() bool {
	if len(k.value) != 8 {
		return false
	}
	return k.Uint64() == done
}

func Uint64Key(id uint64) Key {
	key := Key{make([]byte, 8)}
	binary.BigEndian.PutUint64(key.value, id)
	return key
}

func (key Key) Uint64() uint64 {
	if len(key.value) != 8 {
		return 0
	}
	return binary.BigEndian.Uint64(key.value)
}

func StringKey(id string) Key {
	return Key{[]byte(id)}
}

func (key Key) String() string {
	if key.IsDone() {
		return ""
	}
	return string(key.value)
}

// TODO: abstraction leak
func (key Key) LeakedKeyValue() []byte {
	return key.value
}
