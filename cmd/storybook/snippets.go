package main

import (
	"strconv"
	"strings"
)

// snippetField renders one optional Go struct field line, returning "" when the
// value equals the zero/default so snippets omit defaults.
func snippetField(name, expr string) string {
	if expr == "" {
		return ""
	}
	return name + ": " + expr
}

// snippetStruct formats optional fields into a compact Go struct literal.
func snippetStruct(typeName string, fields ...string) string {
	clean := make([]string, 0, len(fields))
	for _, f := range fields {
		if strings.TrimSpace(f) != "" {
			clean = append(clean, f)
		}
	}
	if len(clean) == 0 {
		return ""
	}
	return typeName + "{\n\t" + strings.Join(clean, ",\n\t") + ",\n}"
}

// snippetCall appends an optional props struct and closes the component call.
func snippetCall(call, typeName string, fields ...string) string {
	st := snippetStruct(typeName, fields...)
	if st == "" {
		return call + ")"
	}
	return call + ", " + st + ")"
}

// snippetBool returns "true" only for true so default-false fields stay omitted.
func snippetBool(v bool) string {
	if v {
		return "true"
	}
	return ""
}

// snippetQuote returns a quoted Go string when non-empty.
func snippetQuote(s string) string {
	if s == "" {
		return ""
	}
	return "\"" + strings.ReplaceAll(s, "\"", "\\\"") + "\""
}

// snippetFloat renders a float32 literal without trailing zeros.
func snippetFloat(v float32) string {
	return strconv.FormatFloat(float64(v), 'f', -1, 32)
}
