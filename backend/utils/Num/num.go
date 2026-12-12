// Package num converts to int32, the type of the integer columns in the database.
package num

import "strconv"

// Parse reads a decimal number and fails if it does not fit into an int32.
func Parse(s string) (int32, error) {
	v, err := strconv.ParseInt(s, 10, 32)
	if err != nil {
		return 0, err
	}
	return int32(v), nil
}

// FromColumn narrows a value read from an integer column. sqlc and null.Int
// hand out nullable columns as int64 although they cannot exceed int32.
func FromColumn(v int64) int32 {
	return int32(v) // #nosec G115 -- the source is a 32 bit database column
}
