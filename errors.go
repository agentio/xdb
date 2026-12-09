package xdb

type xdbError struct {
	Description string
}

func (err xdbError) Error() string { return err.Description }

// This isn't really an error, it just means that we don't want a value passed to an xdb.List() to count against the limit.
var ErrSkip = xdbError{"skipping this entry"}
