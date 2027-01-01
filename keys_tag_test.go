package validator

import (
	"testing"

	. "github.com/go-playground/assert/v2"
)

func TestDiveKeysMissingEndKeys(t *testing.T) {
	validate := New()

	PanicMatches(t, func() {
		_ = validate.Var(map[string]string{"key": "val"}, "dive,keys")
	}, "'keys' tag encountered without a corresponding 'endkeys' tag")

	err := validate.Var(map[string]string{"key": "val"}, "dive,keys,endkeys")
	Equal(t, err, nil)
}
