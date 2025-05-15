package scalar

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"

	"github.com/99designs/gqlgen/graphql"
	"github.com/visakm/archetype/types"
)

// Uint8Hash is a custom scalar type that represents a complex nested structure
// used for storing quiz options. The structure is a map where:
// - Keys are question numbers (uint8)
// - Values are maps, where each map represents answers for that question:
//   - Keys are answer numbers (uint8)
//   - Values are intensity values (uint8)
// This allows efficient storage and retrieval of which answers were selected
// for each question and with what intensity.

func MarshalUint8Hash(value types.Uint8Hash) graphql.Marshaler {
	return graphql.WriterFunc(func(w io.Writer) {
		// Convert the Uint8Hash to a JSON-compatible structure
		// The format will be a map where keys are question numbers (as strings)
		// and values are maps with answer numbers as keys and intensity as values
		jsonMap := make(map[string]map[string]uint8)

		// Iterate through each question number and its answers
		for questionNo, answerMap := range value {
			// Convert question number to string
			questionStr := strconv.FormatUint(uint64(questionNo), 10)

			// Create a new map with string keys for JSON compatibility
			jsonAnswerMap := make(map[string]uint8)

			// Convert each answer number to string and add to the map
			for answerNo, intensity := range answerMap {
				answerStr := strconv.FormatUint(uint64(answerNo), 10)
				jsonAnswerMap[answerStr] = intensity
			}

			jsonMap[questionStr] = jsonAnswerMap
		}

		// Marshal the map to JSON
		jsonBytes, err := json.Marshal(jsonMap)
		if err != nil {
			panic(err)
		}

		// Write the JSON bytes directly, not as a quoted string
		w.Write(jsonBytes)
	})
}

func UnmarshalUint8Hash(v interface{}) (types.Uint8Hash, error) {
	// Try to convert the input to a map[uint8]map[uint8]uint8

	switch v := v.(type) {
	case map[string]interface{}:
		// Initialize the result map
		result := make(types.Uint8Hash)

		// Iterate through the outer map (question numbers)
		for questionStr, answersMap := range v {
			// Convert question number string to uint8
			questionNo, err := strconv.ParseUint(questionStr, 10, 8)
			if err != nil {
				return nil, fmt.Errorf("invalid question number: %s", questionStr)
			}

			// Process the answer map
			answerMap, ok := answersMap.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("expected map of answers for question %d", questionNo)
			}

			// Convert to map[uint8]uint8
			typedAnswerMap := make(types.Uint8KeyValue)
			for answerStr, intensityInterface := range answerMap {
				// Convert answer number string to uint8
				answerNo, err := strconv.ParseUint(answerStr, 10, 8)
				if err != nil {
					return nil, fmt.Errorf("invalid answer number: %s", answerStr)
				}

				// Convert intensity to uint8
				var intensity uint8
				switch i := intensityInterface.(type) {
				case float64:
					if i < 0 || i > 255 {
						return nil, fmt.Errorf("intensity out of range: %f", i)
					}
					intensity = uint8(i)
				case int:
					if i < 0 || i > 255 {
						return nil, fmt.Errorf("intensity out of range: %d", i)
					}
					intensity = uint8(i)
				default:
					return nil, fmt.Errorf("invalid intensity type for answer %d", answerNo)
				}

				typedAnswerMap[uint8(answerNo)] = intensity
			}

			result[uint8(questionNo)] = typedAnswerMap
		}

		return result, nil
	default:
		return nil, fmt.Errorf("expected map for HashNums, got: %T", v)
	}
}
