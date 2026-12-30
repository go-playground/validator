package ur

import (
	"fmt"
	"log"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/go-playground/locales"
	ut "github.com/go-playground/universal-translator"

	"github.com/go-playground/validator/v10"
)

// RegisterDefaultTranslations registers a set of default translations
// for all built in tag's in validator; you may add your own as desired.
func RegisterDefaultTranslations(v *validator.Validate, trans ut.Translator) (err error) {
	translations := []struct {
		tag             string
		translation     string
		override        bool
		customRegisFunc validator.RegisterTranslationsFunc
		customTransFunc validator.TranslationFunc
	}{
		{
			tag:         "required",
			translation: "{0} ایک مطلوبہ فیلڈ ہے",
			override:    false,
		},
		{
			tag:         "required_if",
			translation: "{0} ایک مطلوبہ فیلڈ ہے",
			override:    false,
		},
		{
			tag:         "required_unless",
			translation: "{0} ایک مطلوبہ فیلڈ ہے",
			override:    false,
		},
		{
			tag:         "required_with",
			translation: "{0} ایک مطلوبہ فیلڈ ہے",
			override:    false,
		},
		{
			tag:         "required_with_all",
			translation: "{0} ایک مطلوبہ فیلڈ ہے",
			override:    false,
		},
		{
			tag:         "required_without",
			translation: "{0} ایک مطلوبہ فیلڈ ہے",
			override:    false,
		},
		{
			tag:         "required_without_all",
			translation: "{0} ایک مطلوبہ فیلڈ ہے",
			override:    false,
		},
		{
			tag:         "excluded_if",
			translation: "{0} ایک خارج کردہ فیلڈ ہے",
			override:    false,
		},
		{
			tag:         "excluded_unless",
			translation: "{0} ایک خارج کردہ فیلڈ ہے",
			override:    false,
		},
		{
			tag:         "excluded_with",
			translation: "{0} ایک خارج کردہ فیلڈ ہے",
			override:    false,
		},
		{
			tag:         "excluded_with_all",
			translation: "{0} ایک خارج کردہ فیلڈ ہے",
			override:    false,
		},
		{
			tag:         "excluded_without",
			translation: "{0} ایک خارج کردہ فیلڈ ہے",
			override:    false,
		},
		{
			tag:         "excluded_without_all",
			translation: "{0} ایک خارج کردہ فیلڈ ہے",
			override:    false,
		},
		{
			tag:         "isdefault",
			translation: "{0} کی مقدار ڈیفالٹ ہونی چاہیے",
			override:    false,
		},
		{
			tag: "len",
			customRegisFunc: func(ut ut.Translator) (err error) {
				if err = ut.Add("len-string", "{0} کی لمبائی {1} ہونی چاہیے", false); err != nil {
					return
				}

				if err = ut.AddCardinal("len-string-character", "{0} حرف", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("len-string-character", "{0} حروف", locales.PluralRuleOther, false); err != nil {
					return
				}

				if err = ut.Add("len-number", "{0} کو {1} کے برابر ہونا چاہیے", false); err != nil {
					return
				}

				if err = ut.Add("len-items", "{0} میں {1} ہونا چاہیے", false); err != nil {
					return
				}
				if err = ut.AddCardinal("len-items-item", "{0} آئٹم", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("len-items-item", "{0} آئٹمز", locales.PluralRuleOther, false); err != nil {
					return
				}

				return
			},
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				var err error
				var t string

				var digits uint64
				var kind reflect.Kind

				if idx := strings.Index(fe.Param(), "."); idx != -1 {
					digits = uint64(len(fe.Param()[idx+1:]))
				}

				f64, err := strconv.ParseFloat(fe.Param(), 64)
				if err != nil {
					goto END
				}

				kind = fe.Kind()
				if kind == reflect.Ptr {
					kind = fe.Type().Elem().Kind()
				}

				switch kind {
				case reflect.String:

					var c string

					c, err = ut.C("len-string-character", f64, digits, ut.FmtNumber(f64, digits))
					if err != nil {
						goto END
					}

					t, err = ut.T("len-string", fe.Field(), c)

				case reflect.Slice, reflect.Map, reflect.Array:
					var c string

					c, err = ut.C("len-items-item", f64, digits, ut.FmtNumber(f64, digits))
					if err != nil {
						goto END
					}

					t, err = ut.T("len-items", fe.Field(), c)

				default:
					t, err = ut.T("len-number", fe.Field(), ut.FmtNumber(f64, digits))
				}

			END:
				if err != nil {
					fmt.Printf("warning: error translating FieldError: %s", err)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag: "min",
			customRegisFunc: func(ut ut.Translator) (err error) {
				if err = ut.Add("min-string", "{0} کی لمبائی کم از کم {1} ہونی چاہیے", false); err != nil {
					return
				}

				if err = ut.AddCardinal("min-string-character", "{0} حرف", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("min-string-character", "{0} حروف", locales.PluralRuleOther, false); err != nil {
					return
				}

				if err = ut.Add("min-number", "{0} کو {1} یا اس سے زیادہ ہونا چاہیے", false); err != nil {
					return
				}

				if err = ut.Add("min-items", "{0} میں کم از کم {1} ہونا چاہیے", false); err != nil {
					return
				}
				if err = ut.AddCardinal("min-items-item", "{0} آئٹم", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("min-items-item", "{0} آئٹمز", locales.PluralRuleOther, false); err != nil {
					return
				}

				return
			},
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				var err error
				var t string
				var f64 float64
				var digits uint64
				var kind reflect.Kind

				fn := func() (err error) {
					if idx := strings.Index(fe.Param(), "."); idx != -1 {
						digits = uint64(len(fe.Param()[idx+1:]))
					}

					f64, err = strconv.ParseFloat(fe.Param(), 64)

					return
				}

				kind = fe.Kind()
				if kind == reflect.Ptr {
					kind = fe.Type().Elem().Kind()
				}

				switch kind {
				case reflect.String:

					var c string

					err = fn()
					if err != nil {
						goto END
					}

					c, err = ut.C("min-string-character", f64, digits, ut.FmtNumber(f64, digits))
					if err != nil {
						goto END
					}

					t, err = ut.T("min-string", fe.Field(), c)

				case reflect.Slice, reflect.Map, reflect.Array:
					var c string

					err = fn()
					if err != nil {
						goto END
					}

					c, err = ut.C("min-items-item", f64, digits, ut.FmtNumber(f64, digits))
					if err != nil {
						goto END
					}

					t, err = ut.T("min-items", fe.Field(), c)

				default:
					if fe.Type() == reflect.TypeOf(time.Duration(0)) {
						t, err = ut.T("min-number", fe.Field(), fe.Param())
						goto END
					}

					err = fn()
					if err != nil {
						goto END
					}

					t, err = ut.T("min-number", fe.Field(), ut.FmtNumber(f64, digits))
				}

			END:
				if err != nil {
					fmt.Printf("warning: error translating FieldError: %s", err)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag: "max",
			customRegisFunc: func(ut ut.Translator) (err error) {
				if err = ut.Add("max-string", "{0} کی لمبائی زیادہ سے زیادہ {1} ہونی چاہیے", false); err != nil {
					return
				}

				if err = ut.AddCardinal("max-string-character", "{0} حرف", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("max-string-character", "{0} حروف", locales.PluralRuleOther, false); err != nil {
					return
				}

				if err = ut.Add("max-number", "{0} کو {1} یا اس سے کم ہونا چاہیے", false); err != nil {
					return
				}

				if err = ut.Add("max-items", "{0} میں زیادہ سے زیادہ {1} ہونا چاہیے", false); err != nil {
					return
				}
				if err = ut.AddCardinal("max-items-item", "{0} آئٹم", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("max-items-item", "{0} آئٹمز", locales.PluralRuleOther, false); err != nil {
					return
				}

				return
			},
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				var err error
				var t string
				var f64 float64
				var digits uint64
				var kind reflect.Kind

				fn := func() (err error) {
					if idx := strings.Index(fe.Param(), "."); idx != -1 {
						digits = uint64(len(fe.Param()[idx+1:]))
					}

					f64, err = strconv.ParseFloat(fe.Param(), 64)

					return
				}

				kind = fe.Kind()
				if kind == reflect.Ptr {
					kind = fe.Type().Elem().Kind()
				}

				switch kind {
				case reflect.String:

					var c string

					err = fn()
					if err != nil {
						goto END
					}

					c, err = ut.C("max-string-character", f64, digits, ut.FmtNumber(f64, digits))
					if err != nil {
						goto END
					}

					t, err = ut.T("max-string", fe.Field(), c)

				case reflect.Slice, reflect.Map, reflect.Array:
					var c string

					err = fn()
					if err != nil {
						goto END
					}

					c, err = ut.C("max-items-item", f64, digits, ut.FmtNumber(f64, digits))
					if err != nil {
						goto END
					}

					t, err = ut.T("max-items", fe.Field(), c)

				default:
					if fe.Type() == reflect.TypeOf(time.Duration(0)) {
						t, err = ut.T("max-number", fe.Field(), fe.Param())
						goto END
					}

					err = fn()
					if err != nil {
						goto END
					}

					t, err = ut.T("max-number", fe.Field(), ut.FmtNumber(f64, digits))
				}

			END:
				if err != nil {
					fmt.Printf("warning: error translating FieldError: %s", err)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "eq",
			translation: "{0} {1} کے برابر نہیں ہے",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					fmt.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "ne",
			translation: "{0} کو {1} کے برابر نہیں ہونا چاہیے",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					fmt.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag: "lt",
			customRegisFunc: func(ut ut.Translator) (err error) {
				if err = ut.Add("lt-string", "{0} کی لمبائی {1} سے کم ہونی چاہیے", false); err != nil {
					return
				}

				if err = ut.AddCardinal("lt-string-character", "{0} حرف", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("lt-string-character", "{0} حروف", locales.PluralRuleOther, false); err != nil {
					return
				}

				if err = ut.Add("lt-number", "{0} کو {1} سے کم ہونا چاہیے", false); err != nil {
					return
				}

				if err = ut.Add("lt-items", "{0} میں {1} سے کم ہونا چاہیے", false); err != nil {
					return
				}

				if err = ut.AddCardinal("lt-items-item", "{0} آئٹم", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("lt-items-item", "{0} آئٹمز", locales.PluralRuleOther, false); err != nil {
					return
				}

				if err = ut.Add("lt-datetime", "{0} موجودہ تاریخ اور وقت سے پہلے کا ہونا چاہیے", false); err != nil {
					return
				}

				return
			},
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				var err error
				var t string
				var f64 float64
				var digits uint64
				var kind reflect.Kind

				fn := func() (err error) {
					if idx := strings.Index(fe.Param(), "."); idx != -1 {
						digits = uint64(len(fe.Param()[idx+1:]))
					}

					f64, err = strconv.ParseFloat(fe.Param(), 64)

					return
				}

				kind = fe.Kind()
				if kind == reflect.Ptr {
					kind = fe.Type().Elem().Kind()
				}

				switch kind {
				case reflect.String:

					var c string

					err = fn()
					if err != nil {
						goto END
					}

					c, err = ut.C("lt-string-character", f64, digits, ut.FmtNumber(f64, digits))
					if err != nil {
						goto END
					}

					t, err = ut.T("lt-string", fe.Field(), c)

				case reflect.Slice, reflect.Map, reflect.Array:
					var c string

					err = fn()
					if err != nil {
						goto END
					}

					c, err = ut.C("lt-items-item", f64, digits, ut.FmtNumber(f64, digits))
					if err != nil {
						goto END
					}

					t, err = ut.T("lt-items", fe.Field(), c)

				case reflect.Struct:
					if fe.Type() != reflect.TypeOf(time.Time{}) {
						err = fmt.Errorf("tag '%s' cannot be used on a struct type", fe.Tag())
						goto END
					}

					t, err = ut.T("lt-datetime", fe.Field())

				default:
					err = fn()
					if err != nil {
						goto END
					}

					t, err = ut.T("lt-number", fe.Field(), ut.FmtNumber(f64, digits))
				}

			END:
				if err != nil {
					fmt.Printf("warning: error translating FieldError: %s", err)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag: "lte",
			customRegisFunc: func(ut ut.Translator) (err error) {
				if err = ut.Add("lte-string", "{0} کی لمبائی زیادہ سے زیادہ {1} ہونی چاہیے", false); err != nil {
					return
				}

				if err = ut.AddCardinal("lte-string-character", "{0} حرف", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("lte-string-character", "{0} حروف", locales.PluralRuleOther, false); err != nil {
					return
				}

				if err = ut.Add("lte-number", "{0} کو {1} یا اس سے کم ہونا چاہیے", false); err != nil {
					return
				}

				if err = ut.Add("lte-items", "{0} میں زیادہ سے زیادہ {1} ہونا چاہیے", false); err != nil {
					return
				}

				if err = ut.AddCardinal("lte-items-item", "{0} آئٹم", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("lte-items-item", "{0} آئٹمز", locales.PluralRuleOther, false); err != nil {
					return
				}

				if err = ut.Add("lte-datetime", "{0} موجودہ تاریخ اور وقت کے برابر یا اس سے پہلے کا ہونا چاہیے", false); err != nil {
					return
				}

				return
			},
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				var err error
				var t string
				var f64 float64
				var digits uint64
				var kind reflect.Kind

				fn := func() (err error) {
					if idx := strings.Index(fe.Param(), "."); idx != -1 {
						digits = uint64(len(fe.Param()[idx+1:]))
					}

					f64, err = strconv.ParseFloat(fe.Param(), 64)

					return
				}

				kind = fe.Kind()
				if kind == reflect.Ptr {
					kind = fe.Type().Elem().Kind()
				}

				switch kind {
				case reflect.String:

					var c string

					err = fn()
					if err != nil {
						goto END
					}

					c, err = ut.C("lte-string-character", f64, digits, ut.FmtNumber(f64, digits))
					if err != nil {
						goto END
					}

					t, err = ut.T("lte-string", fe.Field(), c)

				case reflect.Slice, reflect.Map, reflect.Array:
					var c string

					err = fn()
					if err != nil {
						goto END
					}

					c, err = ut.C("lte-items-item", f64, digits, ut.FmtNumber(f64, digits))
					if err != nil {
						goto END
					}

					t, err = ut.T("lte-items", fe.Field(), c)

				case reflect.Struct:
					if fe.Type() != reflect.TypeOf(time.Time{}) {
						err = fmt.Errorf("tag '%s' cannot be used on a struct type", fe.Tag())
						goto END
					}

					t, err = ut.T("lte-datetime", fe.Field())

				default:
					err = fn()
					if err != nil {
						goto END
					}

					t, err = ut.T("lte-number", fe.Field(), ut.FmtNumber(f64, digits))
				}

			END:
				if err != nil {
					fmt.Printf("warning: error translating FieldError: %s", err)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag: "gt",
			customRegisFunc: func(ut ut.Translator) (err error) {
				if err = ut.Add("gt-string", "{0} کی لمبائی {1} سے زیادہ ہونی چاہیے", false); err != nil {
					return
				}

				if err = ut.AddCardinal("gt-string-character", "{0} حرف", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("gt-string-character", "{0} حروف", locales.PluralRuleOther, false); err != nil {
					return
				}

				if err = ut.Add("gt-number", "{0} کو {1} سے بڑا ہونا چاہیے", false); err != nil {
					return
				}

				if err = ut.Add("gt-items", "{0} میں {1} سے زیادہ ہونا چاہیے", false); err != nil {
					return
				}

				if err = ut.AddCardinal("gt-items-item", "{0} آئٹم", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("gt-items-item", "{0} آئٹمز", locales.PluralRuleOther, false); err != nil {
					return
				}

				if err = ut.Add("gt-datetime", "{0} موجودہ تاریخ اور وقت کے بعد کا ہونا چاہیے", false); err != nil {
					return
				}

				return
			},
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				var err error
				var t string
				var f64 float64
				var digits uint64
				var kind reflect.Kind

				fn := func() (err error) {
					if idx := strings.Index(fe.Param(), "."); idx != -1 {
						digits = uint64(len(fe.Param()[idx+1:]))
					}

					f64, err = strconv.ParseFloat(fe.Param(), 64)

					return
				}

				kind = fe.Kind()
				if kind == reflect.Ptr {
					kind = fe.Type().Elem().Kind()
				}

				switch kind {
				case reflect.String:

					var c string

					err = fn()
					if err != nil {
						goto END
					}

					c, err = ut.C("gt-string-character", f64, digits, ut.FmtNumber(f64, digits))
					if err != nil {
						goto END
					}

					t, err = ut.T("gt-string", fe.Field(), c)

				case reflect.Slice, reflect.Map, reflect.Array:
					var c string

					err = fn()
					if err != nil {
						goto END
					}

					c, err = ut.C("gt-items-item", f64, digits, ut.FmtNumber(f64, digits))
					if err != nil {
						goto END
					}

					t, err = ut.T("gt-items", fe.Field(), c)

				case reflect.Struct:
					if fe.Type() != reflect.TypeOf(time.Time{}) {
						err = fmt.Errorf("tag '%s' cannot be used on a struct type", fe.Tag())
						goto END
					}

					t, err = ut.T("gt-datetime", fe.Field())

				default:
					err = fn()
					if err != nil {
						goto END
					}

					t, err = ut.T("gt-number", fe.Field(), ut.FmtNumber(f64, digits))
				}

			END:
				if err != nil {
					fmt.Printf("warning: error translating FieldError: %s", err)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag: "gte",
			customRegisFunc: func(ut ut.Translator) (err error) {
				if err = ut.Add("gte-string", "{0} کی لمبائی کم از کم {1} ہونی چاہیے", false); err != nil {
					return
				}

				if err = ut.AddCardinal("gte-string-character", "{0} حرف", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("gte-string-character", "{0} حروف", locales.PluralRuleOther, false); err != nil {
					return
				}

				if err = ut.Add("gte-number", "{0} کو {1} یا اس سے زیادہ ہونا چاہیے", false); err != nil {
					return
				}

				if err = ut.Add("gte-items", "{0} میں کم از کم {1} ہونا چاہیے", false); err != nil {
					return
				}

				if err = ut.AddCardinal("gte-items-item", "{0} آئٹم", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("gte-items-item", "{0} آئٹمز", locales.PluralRuleOther, false); err != nil {
					return
				}

				if err = ut.Add("gte-datetime", "{0} موجودہ تاریخ اور وقت کے برابر یا اس کے بعد کا ہونا چاہیے", false); err != nil {
					return
				}

				return
			},
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				var err error
				var t string
				var f64 float64
				var digits uint64
				var kind reflect.Kind

				fn := func() (err error) {
					if idx := strings.Index(fe.Param(), "."); idx != -1 {
						digits = uint64(len(fe.Param()[idx+1:]))
					}

					f64, err = strconv.ParseFloat(fe.Param(), 64)

					return
				}

				kind = fe.Kind()
				if kind == reflect.Ptr {
					kind = fe.Type().Elem().Kind()
				}

				switch kind {
				case reflect.String:

					var c string

					err = fn()
					if err != nil {
						goto END
					}

					c, err = ut.C("gte-string-character", f64, digits, ut.FmtNumber(f64, digits))
					if err != nil {
						goto END
					}

					t, err = ut.T("gte-string", fe.Field(), c)

				case reflect.Slice, reflect.Map, reflect.Array:
					var c string

					err = fn()
					if err != nil {
						goto END
					}

					c, err = ut.C("gte-items-item", f64, digits, ut.FmtNumber(f64, digits))
					if err != nil {
						goto END
					}

					t, err = ut.T("gte-items", fe.Field(), c)

				case reflect.Struct:
					if fe.Type() != reflect.TypeOf(time.Time{}) {
						err = fmt.Errorf("tag '%s' cannot be used on a struct type", fe.Tag())
						goto END
					}

					t, err = ut.T("gte-datetime", fe.Field())

				default:
					err = fn()
					if err != nil {
						goto END
					}

					t, err = ut.T("gte-number", fe.Field(), ut.FmtNumber(f64, digits))
				}

			END:
				if err != nil {
					fmt.Printf("warning: error translating FieldError: %s", err)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "eqfield",
			translation: "{0} کو {1} کے برابر ہونا چاہیے",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					log.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "eqcsfield",
			translation: "{0} کو {1} کے برابر ہونا چاہیے",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					log.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "necsfield",
			translation: "{0} {1} کے برابر نہیں ہو سکتا",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					log.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "gtcsfield",
			translation: "{0} کو {1} سے بڑا ہونا چاہیے",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					log.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "gtecsfield",
			translation: "{0} کو {1} سے بڑا یا اس کے برابر ہونا چاہیے",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					log.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "ltcsfield",
			translation: "{0} کو {1} سے کم ہونا چاہیے",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					log.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "ltecsfield",
			translation: "{0} کو {1} سے کم یا اس کے برابر ہونا چاہیے",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					log.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "nefield",
			translation: "{0} {1} کے برابر نہیں ہو سکتا",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					log.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "gtfield",
			translation: "{0} کو {1} سے بڑا ہونا چاہیے",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					log.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "gtefield",
			translation: "{0} کو {1} سے بڑا یا اس کے برابر ہونا چاہیے",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					log.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "ltfield",
			translation: "{0} کو {1} سے کم ہونا چاہیے",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					log.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "ltefield",
			translation: "{0} کو {1} سے کم یا اس کے برابر ہونا چاہیے",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					log.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "alpha",
			translation: "{0} میں صرف حروفِ تہجی ہو سکتے ہیں",
			override:    false,
		},
		{
			tag:         "alphanum",
			translation: "{0} میں صرف حروف اور ہندسے ہو سکتے ہیں",
			override:    false,
		},
		{
			tag:         "alphaspace",
			translation: "{0} میں صرف حروفِ تہجی اور خالی جگہ ہو سکتی ہے",
			override:    false,
		},
		{
			tag:         "alphanumspace",
			translation: "{0} میں صرف حروف، ہندسے اور خالی جگہ ہو سکتی ہے",
			override:    false,
		},
		{
			tag:         "alphaunicode",
			translation: "{0} میں صرف یونیکوڈ حروفِ تہجی ہو سکتے ہیں",
			override:    false,
		},
		{
			tag:         "alphanumunicode",
			translation: "{0} میں صرف یونیکوڈ حروف اور ہندسے ہو سکتے ہیں",
			override:    false,
		},
		{
			tag:         "numeric",
			translation: "{0} ایک درست عددی مقدار ہونی چاہیے",
			override:    false,
		},
		{
			tag:         "number",
			translation: "{0} ایک درست نمبر ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "hexadecimal",
			translation: "{0} ایک درست ہیکساڈیسیمل ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "hexcolor",
			translation: "{0} ایک درست HEX رنگ ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "rgb",
			translation: "{0} ایک درست RGB رنگ ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "rgba",
			translation: "{0} ایک درست RGBA رنگ ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "hsl",
			translation: "{0} ایک درست HSL رنگ ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "hsla",
			translation: "{0} ایک درست HSLA رنگ ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "e164",
			translation: "{0} ایک درست E.164 فارمیٹ شدہ فون نمبر ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "email",
			translation: "{0} ایک درست ای میل ایڈریس ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "url",
			translation: "{0} ایک درست URL ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "uri",
			translation: "{0} ایک درست URI ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "base64",
			translation: "{0} ایک درست Base64 ااسٹرنگ ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "contains",
			translation: "{0} میں متن '{1}' شامل ہونا چاہیے",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					log.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "containsany",
			translation: "{0} میں درج ذیل حروف میں سے کم از کم ایک '{1}' ہونا چاہیے",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					log.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "startswith",
			translation: "{0} کا آغاز '{1}' سے ہونا چاہیے",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					log.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "endswith",
			translation: "{0} کا اختتام '{1}' کے ساتھ ہونا چاہیے",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					log.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "startsnotwith",
			translation: "{0} کا آغاز '{1}' سے نہیں ہونا چاہیے",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					log.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "endsnotwith",
			translation: "{0} کا اختتام '{1}' کے ساتھ نہیں ہونا چاہیے",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					log.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "excludes",
			translation: "{0} میں متن '{1}' شامل نہیں ہو سکتا",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					log.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "excludesall",
			translation: "{0} میں درج ذیل میں سے کوئی حرف نہیں ہو سکتا '{1}'",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					log.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "excludesrune",
			translation: "{0} میں '{1}' شامل نہیں ہو سکتا",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					log.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "isbn",
			translation: "{0} ایک درست ISBN نمبر ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "isbn10",
			translation: "{0} ایک درست ISBN-10 نمبر ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "isbn13",
			translation: "{0} ایک درست ISBN-13 نمبر ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "issn",
			translation: "{0} ایک درست ISSN نمبر ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "urn_rfc2141",
			translation: "{0} ایک درست RFC 2141 URN ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "uuid",
			translation: "{0} ایک درست UUID ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "uuid3",
			translation: "{0} ایک درست ورژن 3 UUID ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "uuid4",
			translation: "{0} ایک درست ورژن 4 UUID ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "uuid5",
			translation: "{0} ایک درست ورژن 5 UUID ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "ulid",
			translation: "{0} ایک درست ULID ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "ascii",
			translation: "{0} میں صرف ASCII حروف ہونے چاہئیں",
			override:    false,
		},
		{
			tag:         "printascii",
			translation: "{0} میں صرف پرنٹ ایبل ASCII حروف ہونے چاہئیں",
			override:    false,
		},
		{
			tag:         "multibyte",
			translation: "{0} میں ملٹی بائٹ حروف ہونے چاہئیں",
			override:    false,
		},
		{
			tag:         "datauri",
			translation: "{0} میں ایک درست ڈیٹا URI ہونا ضروری ہے",
			override:    false,
		},
		{
			tag:         "latitude",
			translation: "{0} میں درست عرض البلد کوآرڈینیٹ ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "longitude",
			translation: "{0} میں ایک درست طول البلد کوآرڈینیٹ ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "ssn",
			translation: "{0} ایک درست SSN نمبر ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "ipv4",
			translation: "{0} ایک درست IPv4 ایڈریس ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "ipv6",
			translation: "{0} ایک درست IPv6 ایڈریس ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "ip",
			translation: "{0} ایک درست IP ایڈریس ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "cidr",
			translation: "{0} میں ایک درست CIDR نوٹیشن ہونا ضروری ہے",
			override:    false,
		},
		{
			tag:         "cidrv4",
			translation: "{0} میں IPv4 ایڈریس کے لیے ایک درست CIDR نوٹیشن ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "cidrv6",
			translation: "{0} میں IPv6 ایڈریس کے لیے ایک درست CIDR نوٹیشن ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "tcp_addr",
			translation: "{0} ایک درست TCP ایڈریس ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "tcp4_addr",
			translation: "{0} ایک درست IPv4 TCP ایڈریس ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "tcp6_addr",
			translation: "{0} ایک درست IPv6 TCP ایڈریس ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "udp_addr",
			translation: "{0} ایک درست UDP ایڈریس ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "udp4_addr",
			translation: "{0} ایک درست IPv4 UDP ایڈریس ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "udp6_addr",
			translation: "{0} ایک درست IPv6 UDP ایڈریس ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "ip_addr",
			translation: "{0} ایک قابل حل IP ایڈریس ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "ip4_addr",
			translation: "{0} ایک قابل حل IPv4 ایڈریس ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "ip6_addr",
			translation: "{0} ایک قابل حل IPv6 ایڈریس ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "unix_addr",
			translation: "{0} ایک قابل حل UNIX ایڈریس ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "mac",
			translation: "{0} میں ایک درست MAC ایڈریس ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "fqdn",
			translation: "{0} ایک درست FQDN ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "unique",
			translation: "{0} میں منفرد مقداریں ہونی چاہئیں",
			override:    false,
		},
		{
			tag:         "iscolor",
			translation: "{0} ایک درست رنگ ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "cron",
			translation: "{0} درست cron ایکسپریشن ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "oneof",
			translation: "{0} کو [{1}] میں سے ایک ہونا چاہیے",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				s, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					log.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}
				return s
			},
		},
		{
			tag:         "json",
			translation: "{0} ایک درست JSON ااسٹرنگ ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "jwt",
			translation: "{0} ایک درست JWT ااسٹرنگ ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "lowercase",
			translation: "{0} چھوٹے حروف میں ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "uppercase",
			translation: "{0} بڑے حروف میں ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "datetime",
			translation: "{0} {1} فارمیٹ سے مماثل نہیں ہے",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					log.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "timezone",
			translation: "{0} ایک درست ٹائم زون ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "postcode_iso3166_alpha2",
			translation: "{0} {1} ملک کے پوسٹ کوڈ فارمیٹ سے مماثل نہیں ہے",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					log.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "postcode_iso3166_alpha2_field",
			translation: "{0} {1} فیلڈ میں ملک کے پوسٹ کوڈ فارمیٹ سے مماثل نہیں ہے",
			override:    false,
			customTransFunc: func(ut ut.Translator, fe validator.FieldError) string {
				t, err := ut.T(fe.Tag(), fe.Field(), fe.Param())
				if err != nil {
					log.Printf("warning: error translating FieldError: %#v", fe)
					return fe.(error).Error()
				}

				return t
			},
		},
		{
			tag:         "boolean",
			translation: "{0} ایک درست بولین مقدار ہونی چاہیے",
			override:    false,
		},
		{
			tag:         "image",
			translation: "{0} ایک درست تصویر ہونی چاہیے",
			override:    false,
		},
		{
			tag:         "mimetype",
			translation: "{0} ایک درست MIME قسم کا ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "cve",
			translation: "{0} ایک درست CVE شناخت کنندہ ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "bcp47_strict_language_tag",
			translation: "{0} کو ایک درست BCP 47 زبان کا ٹیگ ہونا چاہیے",
			override:    false,
		},
		{
			tag:         "validateFn",
			translation: "{0} ایک درست آبجیکٹ ہونا چاہیے",
			override:    false,
		},
	}

	for _, t := range translations {
		if t.customTransFunc != nil && t.customRegisFunc != nil {
			err = v.RegisterTranslation(t.tag, trans, t.customRegisFunc, t.customTransFunc)
		} else if t.customTransFunc != nil && t.customRegisFunc == nil {
			err = v.RegisterTranslation(t.tag, trans, registrationFunc(t.tag, t.translation, t.override), t.customTransFunc)
		} else if t.customTransFunc == nil && t.customRegisFunc != nil {
			err = v.RegisterTranslation(t.tag, trans, t.customRegisFunc, translateFunc)
		} else {
			err = v.RegisterTranslation(t.tag, trans, registrationFunc(t.tag, t.translation, t.override), translateFunc)
		}

		if err != nil {
			return
		}
	}

	return
}

func registrationFunc(tag string, translation string, override bool) validator.RegisterTranslationsFunc {
	return func(ut ut.Translator) (err error) {
		if err = ut.Add(tag, translation, override); err != nil {
			return
		}

		return
	}
}

func translateFunc(ut ut.Translator, fe validator.FieldError) string {
	t, err := ut.T(fe.Tag(), fe.Field())
	if err != nil {
		log.Printf("warning: error translating FieldError: %#v", fe)
		return fe.(error).Error()
	}

	return t
}
