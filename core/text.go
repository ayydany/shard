package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
)

// Problem is something worth showing to the user as one plain sentence.
type Problem string

func (p Problem) Error() string { return string(p) }

// Problemf makes a Problem.
func Problemf(format string, args ...any) error {
	return Problem(fmt.Sprintf(format, args...))
}

// Go's own \s and \w only know ASCII, and notes hold more than that.
const (
	spaces = `\s\v\x{1c}-\x{1f}\x{85}\p{Z}`
	word   = `\p{L}\p{N}_`
)

func isSpace(r rune) bool { return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f) }

func trim(text string) string { return strings.TrimFunc(text, isSpace) }

func blank(text string) bool { return trim(text) == "" }

// oneLine turns every run of white space into one space.
func oneLine(text string) string {
	return strings.Join(strings.FieldsFunc(text, isSpace), " ")
}

// splitNote keeps whatever else is on a line, and says how to join them again.
func splitNote(text string) (lines []string, newline string) {
	newline = "\n"
	if strings.Contains(text, "\r\n") {
		newline = "\r\n"
	}
	return strings.Split(text, newline), newline
}

// plainLines splits on any line ending, for text that is only read.
func plainLines(text string) []string {
	text = strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(text)
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}

// join makes a new slice, so that no part of the note is overwritten in place.
func join(parts ...[]string) []string {
	all := []string{}
	for _, part := range parts {
		all = append(all, part...)
	}
	return all
}

// Encode is JSON without the escapes that are only useful inside HTML.
func Encode(value any) ([]byte, error) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return bytes.TrimRight(out.Bytes(), "\n"), nil
}
