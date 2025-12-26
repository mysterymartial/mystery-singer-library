package api

import (
	"os"
	"strconv"
	"strings"
)

func getMaxBodyBytes() int64 {
	v := strings.TrimSpace(os.Getenv("MAX_BODY_BYTES"))
	if v == "" {
		return 1 << 20 // 1MB
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n <= 0 {
		return 1 << 20
	}
	return n
}





