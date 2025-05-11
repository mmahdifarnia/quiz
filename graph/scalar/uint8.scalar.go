package scalar

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/99designs/gqlgen/graphql"
)

// MarshalInt converts an int32 to a GraphQL integer
func MarshalUInt8(i uint8) graphql.Marshaler {
	return graphql.MarshalInt(int(i))
}

// UnmarshalInt converts a GraphQL integer to an int32
func UnmarshalUInt8(v interface{}) (byte, error) {
	fmt.Printf("UnmarshalUInt8 %T", v)
	switch v := v.(type) {
	case uint8:
		return v, nil
	case int:
		if v >= 0 && v <= 255 {
			return uint8(v), nil
		}
		return 0, fmt.Errorf("integer %d overflows uint8", v)
	case int32:
		if v >= 0 && v <= 255 {
			return uint8(v), nil
		}
		return 0, fmt.Errorf("integer %d overflows uint8", v)
	case int64:
		if v >= 0 && v <= 255 {
			return uint8(v), nil
		}
		return 0, fmt.Errorf("integer %d overflows uint8", v)
	case float64:
		if v >= 0 && v <= 255 && v == float64(int64(v)) {
			return uint8(v), nil
		}
		return 0, fmt.Errorf("float %f cannot be converted to uint8", v)
	case json.Number:
		i, err := v.Int64()
		if err != nil {
			return 0, err
		}
		if i >= 0 && i <= 255 {
			return uint8(i), nil
		}
		return 0, fmt.Errorf("integer %d overflows uint8", i)
	case string:
		i, err := strconv.ParseUint(v, 10, 8)
		if err != nil {
			return 0, err
		}
		return uint8(i), nil
	default:
		return 0, fmt.Errorf("cannot convert %T to uint8", v)
	}
}
