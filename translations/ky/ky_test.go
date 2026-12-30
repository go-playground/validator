package ky

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/go-playground/locales/ky"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
)

func TestTranslations(t *testing.T) {
	locale := ky.New()
	trans, found := ut.New(locale, locale).GetTranslator("ky")
	if !found {
		t.Fatal("Kyrgyz translator not found")
	}

	v := validator.New()
	v.RegisterAlias("contact", "required,email")
	if err := RegisterDefaultTranslations(v, trans); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		tag   string
		value any
		want  string
	}{
		{"required", "", "«Аты» талаасын толтуруңуз"},
		{"contact", "bad", "«Аты» талаасына туура электрондук почта дарегин киргизиңиз"},
		{"iscolor", "bad", "«Аты» талаасындагы түс туура эмес"},
		{"len=1", "Өз", "«Аты» талаасында так 1 белги болушу керек"},
		{"min=3", "Үң", "«Аты» талаасында кеминде 3 белги болушу керек"},
		{"gt=2", "Өн", "«Аты» талаасынын узундугу 2 белгиден көп болушу керек"},
		{"max=1", []int{1, 2}, "«Аты» талаасында эң көп дегенде 1 элемент болушу керек"},
		{"gte=2", [1]int{}, "«Аты» талаасында кеминде 2 элемент болушу керек"},
		{"lt=1", map[string]int{"a": 1}, "«Аты» талаасында 1 элементтен аз болушу керек"},
		{"min=-1.5", -2.0, "«Аты» талаасы үчүн эң кичине маани — -1.5"},
		{"lte=1m30s", 2 * time.Minute, "«Аты» талаасы үчүн эң чоң маани — 1m30s"},
		{"gt", time.Time{}, "«Аты» талаасындагы убакыт азыркы убакыттан кийин болушу керек"},
		{"oneof=бир эки", "үч", "«Аты» талаасына төмөнкү маанилердин бирин киргизиңиз — [бир эки]"},
		{"startswith=Ү", "үү", "«Аты» талаасындагы текст «Ү» менен башталышы керек"},
	}

	for _, tt := range tests {
		t.Run(tt.tag, func(t *testing.T) {
			var errs validator.ValidationErrors
			if err := v.VarWithKey("Аты", tt.value, tt.tag); !errors.As(err, &errs) {
				t.Fatalf("expected a validation error, got %v", err)
			}
			if got := errs.Translate(trans)["Аты"]; got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestKyrgyzStructFields(t *testing.T) {
	locale := ky.New()
	trans, _ := ut.New(locale, locale).GetTranslator("ky")
	v := validator.New()
	if err := RegisterDefaultTranslations(v, trans); err != nil {
		t.Fatal(err)
	}
	v.RegisterTagNameFunc(func(f reflect.StructField) string { return f.Tag.Get("label") })
	form := struct {
		Code    string
		Confirm string `label:"Ырастоо" validate:"eqfield=Code"`
		City    string `label:"Шаар" validate:"required_with=Code"`
	}{Code: "123"}

	var errs validator.ValidationErrors
	if err := v.Struct(form); !errors.As(err, &errs) {
		t.Fatalf("expected validation errors, got %v", err)
	}
	got := errs.Translate(trans)
	if got["Ырастоо"] != "«Ырастоо» жана «Code» талааларынын маанилери бирдей болушу керек" ||
		got["Шаар"] != "«Шаар» талаасын толтуруңуз" {
		t.Errorf("unexpected translations: %v", got)
	}
}

func TestTranslationConflict(t *testing.T) {
	for _, key := range []string{"required", "min-string"} {
		t.Run(key, func(t *testing.T) {
			locale := ky.New()
			trans, _ := ut.New(locale, locale).GetTranslator("ky")
			if err := trans.Add(key, "custom", false); err != nil {
				t.Fatal(err)
			}
			if err := RegisterDefaultTranslations(validator.New(), trans); err == nil {
				t.Fatal("expected a conflicting translation error")
			}
			if got, err := trans.T(key); err != nil || got != "custom" {
				t.Fatalf("existing translation was not preserved: %q, %v", got, err)
			}
		})
	}
}
