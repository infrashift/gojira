package templates

import (
	"fmt"
	"strings"

	cueerrors "cuelang.org/go/cue/errors"

	"github.com/infrashift/mcp-jira/internal/assert"
)

// maxFieldErrors limits the number of field errors that FieldErrors returns.
const maxFieldErrors = 64

// FieldError is one input error for one top-level template field.
// Field is empty when the error applies to the full input.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// inputError keeps the CUE error behind the errBadInput sentinel.
type inputError struct {
	msg   string
	cause error
}

func newInputError(cause error) error {
	assert.That(cause != nil, "input error cause must not be nil")
	msg := fmt.Sprintf("%s: %s", errBadInput, strings.TrimSpace(cueerrors.Details(cause, nil)))
	assert.That(msg != "", "input error text must not be empty")
	return inputError{msg: msg, cause: cause}
}

// Error returns the full text of the input error.
func (e inputError) Error() string {
	assert.That(e.msg != "", "input error text must not be empty")
	assert.That(e.cause != nil, "input error cause must not be nil")
	return e.msg
}

// Unwrap returns the sentinel error and the CUE error.
func (e inputError) Unwrap() []error {
	assert.That(e.cause != nil, "input error cause must not be nil")
	out := []error{errBadInput, e.cause}
	assert.That(len(out) == 2, "input error must unwrap to two errors")
	return out
}

// FieldErrors maps the CUE errors in err to top-level field names.
// Callers use the result to show errors next to form fields or as JSON.
// The result holds one error for each field, in the order of the CUE errors.
// An error that does not apply to one input field gets an empty Field.
// FieldErrors returns nil when err is nil.
func FieldErrors(err error) []FieldError {
	if err == nil {
		return nil
	}
	list := cueerrors.Errors(err)
	out := make([]FieldError, 0, len(list))
	derived := make([]FieldError, 0, len(list))
	index := make(map[string]int, len(list))
	for i := 0; i < len(list) && i < maxFieldErrors; i++ {
		field, isDerived := topField(list[i].Path())
		fe := FieldError{Field: field, Message: errorMessage(list[i])}
		if isDerived {
			derived = append(derived, fe)
			continue
		}
		at, ok := index[field]
		if !ok {
			index[field] = len(out)
			out = append(out, fe)
			continue
		}
		if isHeader(out[at].Message) && !isHeader(fe.Message) {
			out[at] = fe
		}
	}
	if len(out) == 0 && len(derived) > 0 {
		out = append(out, derived[0])
	}
	assert.That(len(out) <= maxFieldErrors, "field errors must stay bounded")
	assert.That(len(derived) <= maxFieldErrors, "derived errors must stay bounded")
	return out
}

// isHeader reports true for a CUE summary line that ends in a colon. CUE
// writes one when no option of an or-expression agrees with the value.
func isHeader(msg string) bool {
	assert.That(len(msg) < 1<<20, "error message must stay bounded")
	trimmed := strings.TrimSpace(msg)
	assert.That(len(trimmed) <= len(msg), "trimmed message must not grow")
	return strings.HasSuffix(trimmed, ":")
}

// topField returns the first input field in path. It skips definition
// names. It reports true for paths into computed or hidden fields.
func topField(path []string) (string, bool) {
	assert.That(len(path) < 1<<16, "CUE error path must stay bounded")
	for i := 0; i < len(path); i++ {
		elem := path[i]
		if strings.HasPrefix(elem, "#") {
			continue
		}
		if strings.HasPrefix(elem, "_") || elem == fieldMarkdown || elem == fieldIssueType {
			return "", true
		}
		return elem, false
	}
	assert.That(path == nil || len(path) < 1<<16, "CUE error path must stay bounded")
	return "", false
}

// msgRequired replaces the CUE text for a value that the input does not give.
const msgRequired = "value is required"

// msgNoOption replaces the CUE text for a value that agrees with no option of an or-expression.
const msgNoOption = "value does not match an allowed option"

// errorMessage returns the CUE error text without the path prefix.
func errorMessage(err cueerrors.Error) string {
	assert.That(err != nil, "CUE error must not be nil")
	format, args := err.Msg()
	msg := fmt.Sprintf(format, args...)
	switch {
	case msg == "":
		msg = err.Error()
	case strings.HasPrefix(msg, "incomplete value"):
		msg = msgRequired
	case strings.Contains(msg, "empty disjunction"):
		msg = msgNoOption
	}
	assert.That(msg != "" || err.Error() == "", "error message must hold text")
	return msg
}
