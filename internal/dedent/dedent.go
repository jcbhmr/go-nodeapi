package dedent

import (
	"strings"
)

// Dedent automatically detects the maximum indentation shared by all lines and
// trims them accordingly.
func Dedent(s string) string {
	curIndent := int(0)
	minIndent := int(0)
	shouldAppend := true
	for _, c := range s {
		switch c {
		case ' ', '\t':
			if shouldAppend {
				curIndent++
			}
		case '\n':
			curIndent = 0
			shouldAppend = true
		default:
			if curIndent > 0 && (minIndent == 0 || curIndent < minIndent) {
				minIndent = curIndent
				curIndent = 0
			}
			shouldAppend = false
		}
	}
	if minIndent == 0 {
		return s
	}

	var omitted int
	shouldOmit := true
	var builder strings.Builder
	var err error
	for _, c := range s {
		switch c {
		case ' ', '\t':
			if shouldOmit {
				if omitted < minIndent {
					omitted++
					continue
				}
				shouldOmit = false
			}
			_, err = builder.WriteRune(c)
		case '\n':
			omitted = 0
			shouldOmit = true
			_, err = builder.WriteRune(c)
		default:
			_, err = builder.WriteRune(c)
		}
		if err != nil {
			panic(err)
		}
	}

	return builder.String()
}
