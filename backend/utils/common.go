package utils

import (
	"fmt"
	"strings"
)

func ConvertToString(v interface{}) string {
	switch val := v.(type) {
	case string:
		return val
	case int:
		return fmt.Sprintf("%d", val)
	case float64:
		floatStr := strings.Split(fmt.Sprintf("%f", val), "e")
		return strings.ReplaceAll(floatStr[0], ".", "")
	case bool:
		return fmt.Sprintf("%t", val)
	default:
		return ""
	}
}
