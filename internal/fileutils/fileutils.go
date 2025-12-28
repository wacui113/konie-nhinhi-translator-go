package fileutils

import (
	"os"

	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

// ReadUnicodeFile reads a file and returns its content as a string.
// It detects UTF-16 LE/BE BOM and converts to UTF-8.
func ReadUnicodeFile(filePath string) (string, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}

	// Check for BOM
	if len(content) >= 2 {
		if content[0] == 0xFF && content[1] == 0xFE {
			// UTF-16 LE
			decoder := unicode.UTF16(unicode.LittleEndian, unicode.UseBOM).NewDecoder()
			decoded, _, err := transform.Bytes(decoder, content)
			if err != nil {
				return "", err
			}
			return string(decoded), nil
		} else if content[0] == 0xFE && content[1] == 0xFF {
			// UTF-16 BE
			decoder := unicode.UTF16(unicode.BigEndian, unicode.UseBOM).NewDecoder()
			decoded, _, err := transform.Bytes(decoder, content)
			if err != nil {
				return "", err
			}
			return string(decoded), nil
		}
	}

	// Assume UTF-8
	return string(content), nil
}

// WriteUnicodeFile writes content to a file.
// Writes as UTF-8 (Go default).
func WriteUnicodeFile(filePath string, content string) error {
	return os.WriteFile(filePath, []byte(content), 0644)
}
