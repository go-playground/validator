package az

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
			translation: "{0} mütləq doldurulmalıdır",
			override:    false,
		},
		{
			tag:         "required_if",
			translation: "{0} mütləq doldurulmalıdır",
			override:    false,
		},
		{
			tag:         "required_unless",
			translation: "{0} mütləq doldurulmalıdır",
			override:    false,
		},
		{
			tag:         "required_with",
			translation: "{0} mütləq doldurulmalıdır",
			override:    false,
		},
		{
			tag:         "required_with_all",
			translation: "{0} mütləq doldurulmalıdır",
			override:    false,
		},
		{
			tag:         "required_without",
			translation: "{0} mütləq doldurulmalıdır",
			override:    false,
		},
		{
			tag:         "required_without_all",
			translation: "{0} mütləq doldurulmalıdır",
			override:    false,
		},
		{
			tag:         "excluded_if",
			translation: "{0} doldurulmamalıdır",
			override:    false,
		},
		{
			tag:         "excluded_unless",
			translation: "{0} doldurulmamalıdır",
			override:    false,
		},
		{
			tag:         "excluded_with",
			translation: "{0} doldurulmamalıdır",
			override:    false,
		},
		{
			tag:         "excluded_with_all",
			translation: "{0} doldurulmamalıdır",
			override:    false,
		},
		{
			tag:         "excluded_without",
			translation: "{0} doldurulmamalıdır",
			override:    false,
		},
		{
			tag:         "excluded_without_all",
			translation: "{0} doldurulmamalıdır",
			override:    false,
		},
		{
			tag:         "isdefault",
			translation: "{0} standart dəyərdə olmalıdır",
			override:    false,
		},
		{
			tag: "len",
			customRegisFunc: func(ut ut.Translator) (err error) {
				if err = ut.Add("len-string", "{0} uzunluğu {1} olmalıdır", false); err != nil {
					return
				}

				if err = ut.AddCardinal("len-string-character", "{0} simvol", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("len-string-character", "{0} simvol", locales.PluralRuleOther, false); err != nil {
					return
				}

				if err = ut.Add("len-number", "{0} {1} dəyərinə bərabər olmalıdır", false); err != nil {
					return
				}

				if err = ut.Add("len-items", "{0} tərkibində {1} olmalıdır", false); err != nil {
					return
				}
				if err = ut.AddCardinal("len-items-item", "{0} element", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("len-items-item", "{0} element", locales.PluralRuleOther, false); err != nil {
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
				if err = ut.Add("min-string", "{0} uzunluğu ən azı {1} olmalıdır", false); err != nil {
					return
				}

				if err = ut.AddCardinal("min-string-character", "{0} simvol", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("min-string-character", "{0} simvol", locales.PluralRuleOther, false); err != nil {
					return
				}

				if err = ut.Add("min-number", "{0} {1} və ya daha böyük olmalıdır", false); err != nil {
					return
				}

				if err = ut.Add("min-items", "{0} tərkibində ən azı {1} olmalıdır", false); err != nil {
					return
				}
				if err = ut.AddCardinal("min-items-item", "{0} element", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("min-items-item", "{0} element", locales.PluralRuleOther, false); err != nil {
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
				if err = ut.Add("max-string", "{0} uzunluğu ən çox {1} olmalıdır", false); err != nil {
					return
				}

				if err = ut.AddCardinal("max-string-character", "{0} simvol", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("max-string-character", "{0} simvol", locales.PluralRuleOther, false); err != nil {
					return
				}

				if err = ut.Add("max-number", "{0} {1} və ya daha kiçik olmalıdır", false); err != nil {
					return
				}

				if err = ut.Add("max-items", "{0} tərkibində ən çox {1} olmalıdır", false); err != nil {
					return
				}
				if err = ut.AddCardinal("max-items-item", "{0} element", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("max-items-item", "{0} element", locales.PluralRuleOther, false); err != nil {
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
			translation: "{0} {1} dəyərinə bərabər deyil",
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
			translation: "{0} {1} dəyərinə bərabər olmamalıdır",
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
				if err = ut.Add("lt-string", "{0} uzunluğu {1} həddindən az olmalıdır", false); err != nil {
					return
				}

				if err = ut.AddCardinal("lt-string-character", "{0} simvol", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("lt-string-character", "{0} simvol", locales.PluralRuleOther, false); err != nil {
					return
				}

				if err = ut.Add("lt-number", "{0} {1} dəyərindən kiçik olmalıdır", false); err != nil {
					return
				}

				if err = ut.Add("lt-items", "{0} tərkibində {1} həddindən az olmalıdır", false); err != nil {
					return
				}

				if err = ut.AddCardinal("lt-items-item", "{0} element", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("lt-items-item", "{0} element", locales.PluralRuleOther, false); err != nil {
					return
				}

				if err = ut.Add("lt-datetime", "{0} cari tarix və vaxtdan əvvəl olmalıdır", false); err != nil {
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
						err = fmt.Errorf("'%s' teqi struktur tipində istifadə edilə bilməz", fe.Tag())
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
				if err = ut.Add("lte-string", "{0} uzunluğu ən çox {1} olmalıdır", false); err != nil {
					return
				}

				if err = ut.AddCardinal("lte-string-character", "{0} simvol", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("lte-string-character", "{0} simvol", locales.PluralRuleOther, false); err != nil {
					return
				}

				if err = ut.Add("lte-number", "{0} {1} və ya daha kiçik olmalıdır", false); err != nil {
					return
				}

				if err = ut.Add("lte-items", "{0} tərkibində ən çox {1} olmalıdır", false); err != nil {
					return
				}

				if err = ut.AddCardinal("lte-items-item", "{0} element", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("lte-items-item", "{0} element", locales.PluralRuleOther, false); err != nil {
					return
				}

				if err = ut.Add("lte-datetime", "{0} cari tarix və vaxtdan əvvəl və ya ona bərabər olmalıdır", false); err != nil {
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
						err = fmt.Errorf("'%s' teqi struktur tipində istifadə edilə bilməz", fe.Tag())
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
				if err = ut.Add("gt-string", "{0} uzunluğu {1} həddindən çox olmalıdır", false); err != nil {
					return
				}

				if err = ut.AddCardinal("gt-string-character", "{0} simvol", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("gt-string-character", "{0} simvol", locales.PluralRuleOther, false); err != nil {
					return
				}

				if err = ut.Add("gt-number", "{0} {1} dəyərindən böyük olmalıdır", false); err != nil {
					return
				}

				if err = ut.Add("gt-items", "{0} tərkibində {1} həddindən çox olmalıdır", false); err != nil {
					return
				}

				if err = ut.AddCardinal("gt-items-item", "{0} element", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("gt-items-item", "{0} element", locales.PluralRuleOther, false); err != nil {
					return
				}

				if err = ut.Add("gt-datetime", "{0} cari tarix və vaxtdan sonra olmalıdır", false); err != nil {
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
						err = fmt.Errorf("'%s' teqi struktur tipində istifadə edilə bilməz", fe.Tag())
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
				if err = ut.Add("gte-string", "{0} uzunluğu ən azı {1} olmalıdır", false); err != nil {
					return
				}

				if err = ut.AddCardinal("gte-string-character", "{0} simvol", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("gte-string-character", "{0} simvol", locales.PluralRuleOther, false); err != nil {
					return
				}

				if err = ut.Add("gte-number", "{0} {1} və ya daha böyük olmalıdır", false); err != nil {
					return
				}

				if err = ut.Add("gte-items", "{0} tərkibində ən azı {1} olmalıdır", false); err != nil {
					return
				}

				if err = ut.AddCardinal("gte-items-item", "{0} element", locales.PluralRuleOne, false); err != nil {
					return
				}

				if err = ut.AddCardinal("gte-items-item", "{0} element", locales.PluralRuleOther, false); err != nil {
					return
				}

				if err = ut.Add("gte-datetime", "{0} cari tarix və vaxtdan sonra və ya ona bərabər olmalıdır", false); err != nil {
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
						err = fmt.Errorf("'%s' teqi struktur tipində istifadə edilə bilməz", fe.Tag())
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
			translation: "{0} {1} dəyərinə bərabər olmalıdır",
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
			translation: "{0} {1} dəyərinə bərabər olmalıdır",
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
			translation: "{0} {1} dəyərinə bərabər ola bilməz",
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
			translation: "{0} {1} dəyərindən böyük olmalıdır",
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
			translation: "{0} {1} dəyərindən böyük və ya ona bərabər olmalıdır",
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
			translation: "{0} {1} dəyərindən kiçik olmalıdır",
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
			translation: "{0} {1} dəyərindən kiçik və ya ona bərabər olmalıdır",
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
			translation: "{0} {1} dəyərinə bərabər ola bilməz",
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
			translation: "{0} {1} dəyərindən böyük olmalıdır",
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
			translation: "{0} {1} dəyərindən böyük və ya ona bərabər olmalıdır",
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
			translation: "{0} {1} dəyərindən kiçik olmalıdır",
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
			translation: "{0} {1} dəyərindən kiçik və ya ona bərabər olmalıdır",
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
			translation: "{0} yalnız hərflərdən ibarət ola bilər",
			override:    false,
		},
		{
			tag:         "alphanum",
			translation: "{0} yalnız hərf və rəqəmlərdən ibarət ola bilər",
			override:    false,
		},
		{
			tag:         "alphaspace",
			translation: "{0} yalnız hərf və boşluqlardan ibarət ola bilər",
			override:    false,
		},
		{
			tag:         "alphanumspace",
			translation: "{0} yalnız hərf, rəqəm və boşluqlardan ibarət ola bilər",
			override:    false,
		},
		{
			tag:         "alphaunicode",
			translation: "{0} yalnız Unicode hərflərindən ibarət ola bilər",
			override:    false,
		},
		{
			tag:         "alphanumunicode",
			translation: "{0} yalnız Unicode hərf və rəqəmlərindən ibarət ola bilər",
			override:    false,
		},
		{
			tag:         "numeric",
			translation: "{0} düzgün ədədi dəyər olmalıdır",
			override:    false,
		},
		{
			tag:         "number",
			translation: "{0} düzgün ədəd olmalıdır",
			override:    false,
		},
		{
			tag:         "hexadecimal",
			translation: "{0} düzgün onaltılıq ədəd olmalıdır",
			override:    false,
		},
		{
			tag:         "hexcolor",
			translation: "{0} düzgün HEX rəngi olmalıdır",
			override:    false,
		},
		{
			tag:         "rgb",
			translation: "{0} düzgün RGB rəngi olmalıdır",
			override:    false,
		},
		{
			tag:         "rgba",
			translation: "{0} düzgün RGBA rəngi olmalıdır",
			override:    false,
		},
		{
			tag:         "hsl",
			translation: "{0} düzgün HSL rəngi olmalıdır",
			override:    false,
		},
		{
			tag:         "hsla",
			translation: "{0} düzgün HSLA rəngi olmalıdır",
			override:    false,
		},
		{
			tag:         "e164",
			translation: "{0} düzgün E.164 formatında telefon nömrəsi olmalıdır",
			override:    false,
		},
		{
			tag:         "email",
			translation: "{0} düzgün e-poçt ünvanı olmalıdır",
			override:    false,
		},
		{
			tag:         "url",
			translation: "{0} düzgün URL olmalıdır",
			override:    false,
		},
		{
			tag:         "uri",
			translation: "{0} düzgün URI olmalıdır",
			override:    false,
		},
		{
			tag:         "base64",
			translation: "{0} düzgün Base64 sətri olmalıdır",
			override:    false,
		},
		{
			tag:         "contains",
			translation: "{0} tərkibində '{1}' mətni olmalıdır",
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
			translation: "{0} tərkibində '{1}' simvollarından ən azı biri olmalıdır",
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
			translation: "{0} '{1}' ilə başlamalıdır",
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
			translation: "{0} '{1}' ilə bitməlidir",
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
			translation: "{0} '{1}' ilə başlamamalıdır",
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
			translation: "{0} '{1}' ilə bitməməlidir",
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
			translation: "{0} tərkibində '{1}' mətni ola bilməz",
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
			translation: "{0} tərkibində '{1}' simvollarından heç biri ola bilməz",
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
			translation: "{0} tərkibində '{1}' ola bilməz",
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
			translation: "{0} düzgün ISBN nömrəsi olmalıdır",
			override:    false,
		},
		{
			tag:         "isbn10",
			translation: "{0} düzgün ISBN-10 nömrəsi olmalıdır",
			override:    false,
		},
		{
			tag:         "isbn13",
			translation: "{0} düzgün ISBN-13 nömrəsi olmalıdır",
			override:    false,
		},
		{
			tag:         "issn",
			translation: "{0} düzgün ISSN nömrəsi olmalıdır",
			override:    false,
		},
		{
			tag:         "urn_rfc2141",
			translation: "{0} düzgün RFC 2141 URN olmalıdır",
			override:    false,
		},
		{
			tag:         "uuid",
			translation: "{0} düzgün UUID olmalıdır",
			override:    false,
		},
		{
			tag:         "uuid3",
			translation: "{0} düzgün 3-cü versiya UUID olmalıdır",
			override:    false,
		},
		{
			tag:         "uuid4",
			translation: "{0} düzgün 4-cü versiya UUID olmalıdır",
			override:    false,
		},
		{
			tag:         "uuid5",
			translation: "{0} düzgün 5-ci versiya UUID olmalıdır",
			override:    false,
		},
		{
			tag:         "uuid7",
			translation: "{0} düzgün 7-ci versiya UUID olmalıdır",
			override:    false,
		},
		{
			tag:         "ulid",
			translation: "{0} düzgün ULID olmalıdır",
			override:    false,
		},
		{
			tag:         "ascii",
			translation: "{0} tərkibində yalnız ASCII simvolları olmalıdır",
			override:    false,
		},
		{
			tag:         "printascii",
			translation: "{0} tərkibində yalnız çap edilə bilən ASCII simvolları olmalıdır",
			override:    false,
		},
		{
			tag:         "multibyte",
			translation: "{0} tərkibində çoxbaytlı simvollar olmalıdır",
			override:    false,
		},
		{
			tag:         "datauri",
			translation: "{0} tərkibində düzgün Data URI olmalıdır",
			override:    false,
		},
		{
			tag:         "latitude",
			translation: "{0} tərkibində düzgün enlik koordinatları olmalıdır",
			override:    false,
		},
		{
			tag:         "longitude",
			translation: "{0} tərkibində düzgün uzunluq koordinatları olmalıdır",
			override:    false,
		},
		{
			tag:         "ssn",
			translation: "{0} düzgün SSN nömrəsi olmalıdır",
			override:    false,
		},
		{
			tag:         "ipv4",
			translation: "{0} düzgün IPv4 ünvanı olmalıdır",
			override:    false,
		},
		{
			tag:         "ipv6",
			translation: "{0} düzgün IPv6 ünvanı olmalıdır",
			override:    false,
		},
		{
			tag:         "ip",
			translation: "{0} düzgün IP ünvanı olmalıdır",
			override:    false,
		},
		{
			tag:         "cidr",
			translation: "{0} tərkibində düzgün CIDR yazılışı olmalıdır",
			override:    false,
		},
		{
			tag:         "cidrv4",
			translation: "{0} tərkibində IPv4 ünvanı üçün düzgün CIDR yazılışı olmalıdır",
			override:    false,
		},
		{
			tag:         "cidrv6",
			translation: "{0} tərkibində IPv6 ünvanı üçün düzgün CIDR yazılışı olmalıdır",
			override:    false,
		},
		{
			tag:         "tcp_addr",
			translation: "{0} düzgün TCP ünvanı olmalıdır",
			override:    false,
		},
		{
			tag:         "tcp4_addr",
			translation: "{0} düzgün IPv4 TCP ünvanı olmalıdır",
			override:    false,
		},
		{
			tag:         "tcp6_addr",
			translation: "{0} düzgün IPv6 TCP ünvanı olmalıdır",
			override:    false,
		},
		{
			tag:         "udp_addr",
			translation: "{0} düzgün UDP ünvanı olmalıdır",
			override:    false,
		},
		{
			tag:         "udp4_addr",
			translation: "{0} düzgün IPv4 UDP ünvanı olmalıdır",
			override:    false,
		},
		{
			tag:         "udp6_addr",
			translation: "{0} düzgün IPv6 UDP ünvanı olmalıdır",
			override:    false,
		},
		{
			tag:         "ip_addr",
			translation: "{0} həll edilə bilən IP ünvanı olmalıdır",
			override:    false,
		},
		{
			tag:         "ip4_addr",
			translation: "{0} həll edilə bilən IPv4 ünvanı olmalıdır",
			override:    false,
		},
		{
			tag:         "ip6_addr",
			translation: "{0} həll edilə bilən IPv6 ünvanı olmalıdır",
			override:    false,
		},
		{
			tag:         "unix_addr",
			translation: "{0} həll edilə bilən UNIX ünvanı olmalıdır",
			override:    false,
		},
		{
			tag:         "mac",
			translation: "{0} tərkibində düzgün MAC ünvanı olmalıdır",
			override:    false,
		},
		{
			tag:         "fqdn",
			translation: "{0} düzgün FQDN olmalıdır",
			override:    false,
		},
		{
			tag:         "unique",
			translation: "{0} yalnız unikal dəyərlərdən ibarət olmalıdır",
			override:    false,
		},
		{
			tag:         "iscolor",
			translation: "{0} düzgün rəng olmalıdır",
			override:    false,
		},
		{
			tag:         "cron",
			translation: "{0} düzgün cron ifadəsi olmalıdır",
			override:    false,
		},
		{
			tag:         "oneof",
			translation: "{0} bunlardan biri olmalıdır: [{1}]",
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
			translation: "{0} düzgün JSON sətri olmalıdır",
			override:    false,
		},
		{
			tag:         "jwt",
			translation: "{0} düzgün JWT sətri olmalıdır",
			override:    false,
		},
		{
			tag:         "lowercase",
			translation: "{0} kiçik hərflərlə yazılmalıdır",
			override:    false,
		},
		{
			tag:         "uppercase",
			translation: "{0} böyük hərflərlə yazılmalıdır",
			override:    false,
		},
		{
			tag:         "datetime",
			translation: "{0} {1} formatına uyğun deyil",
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
			translation: "{0} düzgün saat qurşağı olmalıdır",
			override:    false,
		},
		{
			tag:         "postcode_iso3166_alpha2",
			translation: "{0} {1} ölkəsinin poçt indeksi formatına uyğun deyil",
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
			translation: "{0} {1} sahəsindəki ölkənin poçt indeksi formatına uyğun deyil",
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
			translation: "{0} düzgün məntiqi (boolean) dəyər olmalıdır",
			override:    false,
		},
		{
			tag:         "image",
			translation: "{0} düzgün şəkil olmalıdır",
			override:    false,
		},
		{
			tag:         "mimetype",
			translation: "{0} düzgün MIME tipi olmalıdır",
			override:    false,
		},
		{
			tag:         "cve",
			translation: "{0} düzgün CVE identifikatoru olmalıdır",
			override:    false,
		},
		{
			tag:         "bcp47_strict_language_tag",
			translation: "{0} düzgün BCP 47 dil teqi olmalıdır",
			override:    false,
		},
		{
			tag:         "validateFn",
			translation: "{0} düzgün obyekt olmalıdır",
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
