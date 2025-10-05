package helpers

import (
	"strings"

	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

func TrimNormalize(str string) string {
	trimStr := strings.TrimSpace(str)

	normStr, _, _ := transform.String(transform.Chain(norm.NFC), trimStr)

	return normStr
}
