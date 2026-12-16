package repository

import (
	"fmt"
	"strings"

	"go.mongodb.org/mongo-driver/bson"
)

// Sanitize recursively walks a bson.M and removes any key that starts with
// "$" or ".", which are MongoDB operator prefixes. This prevents NoSQL
// injection when user-supplied JSON is converted directly into bson.M query
// or update documents.
//
// A copy is returned; the input map is not mutated. If a key starting with
// "$" or "." is found at any nesting level, an error is returned so the
// caller can reject the request with a 400 instead of silently stripping
// potentially malicious input.
func Sanitize(m bson.M) (bson.M, error) {
	out := make(bson.M, len(m))
	for k, v := range m {
		if len(k) > 0 && (k[0] == '$' || strings.Contains(k, ".")) {
			return nil, fmt.Errorf("invalid key %q: keys must not start with '$' or contain '.'", k)
		}
		switch val := v.(type) {
		case bson.M:
			sanitized, err := Sanitize(val)
			if err != nil {
				return nil, err
			}
			out[k] = sanitized
		case map[string]interface{}:
			// Handle untyped maps from JSON decoding.
			asBSON := bson.M(val)
			sanitized, err := Sanitize(asBSON)
			if err != nil {
				return nil, err
			}
			out[k] = sanitized
		default:
			out[k] = v
		}
	}
	return out, nil
}
