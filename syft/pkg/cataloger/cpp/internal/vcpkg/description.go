package vcpkg

import (
	"encoding/json"
	"fmt"
)

// description is a vcpkg "description" field, which may be a single string or an array of strings
// (see https://learn.microsoft.com/en-us/vcpkg/reference/vcpkg-json#description). It is normalized to a list of paragraphs.
type description []string

func (d *description) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		*d = description{s}
		return nil
	}
	var list []string
	if err := json.Unmarshal(data, &list); err != nil {
		return fmt.Errorf("vcpkg description must be a string or an array of strings: %w", err)
	}
	*d = list
	return nil
}
