package utils

import (
	"bytes"
	"encoding/json"
)

func PrettyJSON(input string) string {
	var out bytes.Buffer
	err := json.Indent(&out, []byte(input), "", "  ")
	if err != nil {
		return input
	}
	return out.String()
}
