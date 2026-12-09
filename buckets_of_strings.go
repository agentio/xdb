package xdb

func TxSaveString(tx Tx, kind, id Key, value string, options TxSaveOptions) error {
	return TxSaveBytes(tx, kind, id, []byte(value), options)
}

func RxGetString(rx Rx, kind, id Key) (string, error) {
	bytes, err := RxGetBytes(rx, kind, id)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func RxListStrings(rx Rx, kind Key, options RxListOptions) ([]Key, []string, Key, error) {
	keys := []Key{}
	values := []string{}
	cursor, err := RxList(rx, kind, options, func(k, v []byte) error {
		keys = append(keys, Key{k})
		values = append(values, string(v))
		return nil
	})
	return keys, values, cursor, err
}
