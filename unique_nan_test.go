package validator

import (
	"math"
	"testing"
)

func TestUniqueValidationNaNMapKeys(t *testing.T) {
	tests := []struct {
		name    string
		input   map[float64]string
		entries int
		wantErr bool
	}{
		{
			name:    "single NaN key",
			input:   map[float64]string{math.NaN(): "a"},
			entries: 1,
		},
		{
			name:    "multiple NaN keys with distinct values",
			input:   map[float64]string{math.NaN(): "a", math.NaN(): "b"},
			entries: 2,
		},
		{
			name:    "multiple NaN keys with duplicate values",
			input:   map[float64]string{math.NaN(): "a", math.NaN(): "a"},
			entries: 2,
			wantErr: true,
		},
	}

	validate := New()
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if len(test.input) != test.entries {
				t.Fatalf("test map has %d entries, expected %d", len(test.input), test.entries)
			}

			err := validate.Var(test.input, "unique")
			if !test.wantErr {
				if err != nil {
					t.Fatalf("distinct map values failed unique validation: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("duplicate map values passed unique validation")
			}
			errs, ok := err.(ValidationErrors)
			if !ok || len(errs) == 0 || errs[0].Tag() != "unique" {
				t.Fatalf("expected a unique ValidationError, got %v", err)
			}
		})
	}
}
