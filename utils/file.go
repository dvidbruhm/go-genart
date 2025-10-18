package utils

import (
	"strings"
	"time"
)

func UniquePath(suffix string) string {
	return strings.ReplaceAll(time.Now().Format(time.RFC3339)+"_"+suffix, ":", "")
}
