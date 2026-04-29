package headers

import (
	"bytes"
	"fmt"
	"strings"
)

type Headers map[string]string

func NewHeaders() Headers {
	return make(Headers)
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	eolBytes := []byte("\r\n")
	whiteSpaceBytes := []byte(" ")
	eolPosition := bytes.Index(data, eolBytes)
	if eolPosition == -1 {
		return 0, false, nil
	}
	if eolPosition == 0 {
		return len(eolBytes), true, nil
	}

	headerLineBytes := data[:eolPosition]
	separator := []byte(":")

	parts := bytes.SplitN(headerLineBytes, separator, 2)

	if len(parts) != 2 {
		return 0, false, fmt.Errorf("Wrong header format, seems like missing column or value.")
	}
	key := bytes.ToLower(parts[0])
	value := parts[1]

	key = bytes.TrimLeft(key, " ")
	if len(key) == 0 {
		return 0, false, fmt.Errorf("Empty header key.")
	}
	if bytes.Contains(key, whiteSpaceBytes) {
		return 0, false, fmt.Errorf("Wrong whitespaces in header key.")
	}

	value = bytes.TrimSpace(value)

	keyStr := string(key)
	valueStr := string(value)

	for _, r := range keyStr {
		if !isValidHeaderChar(r) {
			return 0, false, fmt.Errorf("Unaccessible character: '%c' in header key.", r)
		}
	}

	if _, ok := h[keyStr]; ok {
		h[keyStr] += fmt.Sprintf(", %s", valueStr)
	} else {
		h[keyStr] = valueStr
	}

	return eolPosition + len(eolBytes), false, nil
}

func (h Headers) Get(key string) string {
	return h[key]
}

func (h Headers) Override(key string, value string) {
	h[strings.ToLower(key)] = value
}

func (h Headers) Delete(key string) {
	delete(h, key)
}

func isValidHeaderChar(r rune) bool {
	if isSpecial(r) {
		return true
	}

	if r >= '0' && r <= '9' {
		return true
	}

	if r >= 'a' && r <= 'z' {
		return true
	}

	return false
}

func isSpecial(r rune) bool {
	switch r {
	case '!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~':
		return true
	}
	return false
}
