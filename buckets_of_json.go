package xdb

import (
	"encoding/json"
)

func TxSaveJson[T any](tx Tx, kind Key, id Key, value *T, options TxSaveOptions) error {
	bytes, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return TxSaveBytes(tx, kind, id, bytes, options)
}

func RxGetJson[T any](rx Rx, kind, id Key) (*T, error) {
	doc, err := RxGetString(rx, kind, id)
	if err != nil {
		return nil, err
	}
	if len(doc) == 0 {
		return nil, nil
	}
	var value T
	err = json.Unmarshal([]byte(doc), &value)
	return &value, err
}

func RxListJson[T any](rx Rx, kind Key, options RxListOptions) ([]Key, []*T, Key, error) {
	keys := []Key{}
	values := []*T{}
	cursor, err := RxList(rx, kind, options, func(k, v []byte) error {
		keys = append(keys, Key{k})
		var value T
		if err := json.Unmarshal(v, &value); err != nil {
			return err
		}
		values = append(values, &value)
		return nil
	})
	return keys, values, cursor, err
}
