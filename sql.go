package sonyflake

import (
	"database/sql/driver"
	"fmt"
	"strconv"
)

// ID is a type alias for Sonyflake IDs that implements sql.Scanner and driver.Valuer interfaces.
type ID uint64

// Scan implements the sql.Scanner interface so Sonyflake IDs can be read from databases transparently.
// Currently, database types that map to int64, string, and []byte are supported.
func (id *ID) Scan(src interface{}) error {
	switch src := src.(type) {
	case nil:
		return nil
	case int64:
		*id = ID(src)
	case uint64:
		*id = ID(src)
	case string:
		if src == "" {
			return nil
		}
		v, err := strconv.ParseUint(src, 10, 64)
		if err != nil {
			return fmt.Errorf("Scan: %v", err)
		}
		*id = ID(v)
	case []byte:
		if len(src) == 0 {
			return nil
		}
		v, err := strconv.ParseUint(string(src), 10, 64)
		if err != nil {
			return fmt.Errorf("Scan: %v", err)
		}
		*id = ID(v)
	default:
		return fmt.Errorf("Scan: unable to scan type %T into ID", src)
	}
	return nil
}

// Value implements the driver.Valuer interface so Sonyflake IDs can be written to databases transparently.
// Sonyflake IDs map to int64 values which correspond to BIGINT in most databases.
func (id ID) Value() (driver.Value, error) {
	return int64(id), nil
}
