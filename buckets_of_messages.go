package xdb

import (
	"google.golang.org/protobuf/proto"
)

// https://konradreiche.com/blog/a-generic-protobuf-reader-with-go-type-parameters/
type Proto[T any] interface {
	proto.Message
	*T
}

func TxSaveMessage[T any, P Proto[T]](tx Tx, kind, id Key, value P, options TxSaveOptions) error {
	bytes, err := proto.Marshal(value)
	if err != nil {
		return err
	}
	return TxSaveBytes(tx, kind, id, bytes, options)
}

func RxGetMessage[T any, P Proto[T]](rx Rx, kind, id Key) (P, error) {
	doc, err := RxGetBytes(rx, kind, id)
	if err != nil {
		return nil, err
	}
	if len(doc) == 0 {
		return nil, nil
	}
	var value P = new(T)
	err = proto.Unmarshal(doc, value)
	return value, err
}

func RxListMessages[T any, P Proto[T]](rx Rx, kind Key, options RxListOptions) ([]Key, []P, Key, error) {
	keys := []Key{}
	messages := []P{}
	cursor, err := RxList(rx, kind, options, func(k, v []byte) error {
		keys = append(keys, Key{k})
		var message P = new(T)
		if err := proto.Unmarshal(v, message); err != nil {
			return err
		}
		messages = append(messages, message)
		return nil
	})
	return keys, messages, cursor, err
}

/////////////

func TxSaveCollectionMessage[T any, P Proto[T]](tx Tx, kind, collection, id Key, value P, options TxSaveOptions) error {
	bytes, err := proto.Marshal(value)
	if err != nil {
		return err
	}
	return TxSaveCollectionBytes(tx, kind, collection, id, bytes, options)
}

func RxGetCollectionMessage[T any, P Proto[T]](rx Rx, kind, collection, id Key) (P, error) {
	doc, err := RxGetCollectionBytes(rx, kind, collection, id)
	if err != nil {
		return nil, err
	}
	if len(doc) == 0 {
		return nil, nil
	}
	var value P = new(T)
	err = proto.Unmarshal(doc, value)
	return value, err
}

func RxListCollectionMessages[T any, P Proto[T]](rx Rx, kind, collection Key, options RxListOptions) ([]Key, []P, Key, error) {
	keys := []Key{}
	messages := []P{}
	cursor, err := RxListCollection(rx, kind, collection, options, func(k, v []byte) error {
		keys = append(keys, Key{k})
		var message P = new(T)
		if err := proto.Unmarshal(v, message); err != nil {
			return err
		}
		messages = append(messages, message)
		return nil
	})
	return keys, messages, cursor, err
}
