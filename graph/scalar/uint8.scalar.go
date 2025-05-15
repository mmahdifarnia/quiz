package scalar

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/99designs/gqlgen/graphql"
)

// MarshalInt converts an int32 to a GraphQL integer
func MarshalUint8(i uint8) graphql.Marshaler {
	return graphql.MarshalInt(int(i))
}

// UnmarshalInt converts a GraphQL integer to an int32
func UnmarshalUint8(v interface{}) (byte, error) {

	switch v := v.(type) {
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
