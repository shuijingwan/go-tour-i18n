package i18n

import (
	"bytes"
	"fmt"
	"unicode/utf8"
)

// ValidReviewID uses the same identifier contract for native and Integrated Surface.
func ValidReviewID(id string) bool { return reviewIDPattern.MatchString(id) }

// ValidateReviewerMarkdown checks new evidence without changing any bytes.
// Historical receipts remain bound to their original format and digest.
func ValidateReviewerMarkdown(path string, data []byte) error {
	formatError := func(line int, reason string) error {
		return fmt.Errorf("%s: line %d: %s", path, line, reason)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return formatError(1, "file is empty")
	}
	if bytes.HasPrefix(data, []byte{0xef, 0xbb, 0xbf}) {
		return formatError(1, "UTF-8 BOM is not allowed")
	}
	if !utf8.Valid(data) {
		for offset := 0; offset < len(data); {
			_, size := utf8.DecodeRune(data[offset:])
			if size == 1 && data[offset] >= utf8.RuneSelf {
				line := bytes.Count(data[:offset], []byte{'\n'}) + 1
				return formatError(line, "invalid UTF-8")
			}
			offset += size
		}
		return formatError(1, "invalid UTF-8")
	}
	for offset, value := range data {
		if value == 0 {
			return formatError(bytes.Count(data[:offset], []byte{'\n'})+1, "NUL is not allowed")
		}
		if value != '\r' {
			continue
		}
		line := bytes.Count(data[:offset], []byte{'\n'}) + 1
		if offset+1 < len(data) && data[offset+1] == '\n' {
			return formatError(line, "CRLF newline is not allowed; use LF")
		}
		return formatError(line, "carriage return is not allowed; use LF newlines")
	}
	lineStart := 0
	lineNumber := 1
	for lineStart < len(data) {
		lineEnd := bytes.IndexByte(data[lineStart:], '\n')
		if lineEnd < 0 {
			lineEnd = len(data)
		} else {
			lineEnd += lineStart
		}
		if lineEnd > lineStart && (data[lineEnd-1] == ' ' || data[lineEnd-1] == '\t') {
			return formatError(lineNumber, "trailing space or tab is not allowed")
		}
		if lineEnd == len(data) {
			break
		}
		lineStart = lineEnd + 1
		lineNumber++
	}
	if data[len(data)-1] != '\n' {
		return formatError(bytes.Count(data, []byte{'\n'})+1, "file must end with exactly one LF")
	}
	if len(data) >= 2 && data[len(data)-2] == '\n' {
		return formatError(bytes.Count(data[:len(data)-1], []byte{'\n'})+1, "extra blank line at end of file")
	}
	return nil
}
