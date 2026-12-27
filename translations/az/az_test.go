package az

import (
	"testing"
	"time"

	. "github.com/go-playground/assert/v2"
	"github.com/go-playground/locales"
	azerbaijani "github.com/go-playground/locales/az"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
)

type Foo struct{}

func (Foo) IsBar() bool { return false }

func TestTranslations(t *testing.T) {
	eng := azerbaijani.New()
	uni := ut.New(eng, eng)
	trans, _ := uni.GetTranslator("az")

	validate := validator.New()

	err := RegisterDefaultTranslations(validate, trans)
	Equal(t, err, nil)

	type Inner struct {
		EqCSFieldString    string
		NeCSFieldString    string
		GtCSFieldString    string
		GteCSFieldString   string
		LtCSFieldString    string
		LteCSFieldString   string
		RequiredIf         string
		RequiredUnless     string
		RequiredWith       string
		RequiredWithAll    string
		RequiredWithout    string
		RequiredWithoutAll string
		ExcludedIf         string
		ExcludedUnless     string
		ExcludedWith       string
		ExcludedWithAll    string
		ExcludedWithout    string
		ExcludedWithoutAll string
	}

	type Test struct {
		Inner                 Inner
		RequiredString        string            `validate:"required"`
		RequiredNumber        int               `validate:"required"`
		RequiredMultiple      []string          `validate:"required"`
		RequiredIf            string            `validate:"required_if=Inner.RequiredIf abcd"`
		RequiredUnless        string            `validate:"required_unless=Inner.RequiredUnless abcd"`
		RequiredWith          string            `validate:"required_with=Inner.RequiredWith"`
		RequiredWithAll       string            `validate:"required_with_all=Inner.RequiredWith Inner.RequiredWithAll"`
		RequiredWithout       string            `validate:"required_without=Inner.RequiredWithout"`
		RequiredWithoutAll    string            `validate:"required_without_all=Inner.RequiredWithout Inner.RequiredWithoutAll"`
		ExcludedIf            string            `validate:"excluded_if=Inner.ExcludedIf abcd"`
		ExcludedUnless        string            `validate:"excluded_unless=Inner.ExcludedUnless abcd"`
		ExcludedWith          string            `validate:"excluded_with=Inner.ExcludedWith"`
		ExcludedWithout       string            `validate:"excluded_with_all=Inner.ExcludedWithAll"`
		ExcludedWithAll       string            `validate:"excluded_without=Inner.ExcludedWithout"`
		ExcludedWithoutAll    string            `validate:"excluded_without_all=Inner.ExcludedWithoutAll"`
		IsDefault             string            `validate:"isdefault"`
		LenString             string            `validate:"len=1"`
		LenNumber             float64           `validate:"len=1113.00"`
		LenMultiple           []string          `validate:"len=7"`
		MinString             string            `validate:"min=1"`
		MinNumber             float64           `validate:"min=1113.00"`
		MinMultiple           []string          `validate:"min=7"`
		MaxString             string            `validate:"max=3"`
		MaxNumber             float64           `validate:"max=1113.00"`
		MaxMultiple           []string          `validate:"max=7"`
		EqString              string            `validate:"eq=3"`
		EqNumber              float64           `validate:"eq=2.33"`
		EqMultiple            []string          `validate:"eq=7"`
		NeString              string            `validate:"ne="`
		NeNumber              float64           `validate:"ne=0.00"`
		NeMultiple            []string          `validate:"ne=0"`
		LtString              string            `validate:"lt=3"`
		LtNumber              float64           `validate:"lt=5.56"`
		LtMultiple            []string          `validate:"lt=2"`
		LtTime                time.Time         `validate:"lt"`
		LteString             string            `validate:"lte=3"`
		LteNumber             float64           `validate:"lte=5.56"`
		LteMultiple           []string          `validate:"lte=2"`
		LteTime               time.Time         `validate:"lte"`
		GtString              string            `validate:"gt=3"`
		GtNumber              float64           `validate:"gt=5.56"`
		GtMultiple            []string          `validate:"gt=2"`
		GtTime                time.Time         `validate:"gt"`
		GteString             string            `validate:"gte=3"`
		GteNumber             float64           `validate:"gte=5.56"`
		GteMultiple           []string          `validate:"gte=2"`
		GteTime               time.Time         `validate:"gte"`
		EqFieldString         string            `validate:"eqfield=MaxString"`
		EqCSFieldString       string            `validate:"eqcsfield=Inner.EqCSFieldString"`
		NeCSFieldString       string            `validate:"necsfield=Inner.NeCSFieldString"`
		GtCSFieldString       string            `validate:"gtcsfield=Inner.GtCSFieldString"`
		GteCSFieldString      string            `validate:"gtecsfield=Inner.GteCSFieldString"`
		LtCSFieldString       string            `validate:"ltcsfield=Inner.LtCSFieldString"`
		LteCSFieldString      string            `validate:"ltecsfield=Inner.LteCSFieldString"`
		NeFieldString         string            `validate:"nefield=EqFieldString"`
		GtFieldString         string            `validate:"gtfield=MaxString"`
		GteFieldString        string            `validate:"gtefield=MaxString"`
		LtFieldString         string            `validate:"ltfield=MaxString"`
		LteFieldString        string            `validate:"ltefield=MaxString"`
		AlphaString           string            `validate:"alpha"`
		AlphanumString        string            `validate:"alphanum"`
		AlphaSpaceString      string            `validate:"alphaspace"`
		AlphaNumSpaceString   string            `validate:"alphanumspace"`
		AlphaUnicodeString    string            `validate:"alphaunicode"`
		AlphaNumUnicodeString string            `validate:"alphanumunicode"`
		NumericString         string            `validate:"numeric"`
		NumberString          string            `validate:"number"`
		HexadecimalString     string            `validate:"hexadecimal"`
		HexColorString        string            `validate:"hexcolor"`
		RGBColorString        string            `validate:"rgb"`
		RGBAColorString       string            `validate:"rgba"`
		HSLColorString        string            `validate:"hsl"`
		HSLAColorString       string            `validate:"hsla"`
		Email                 string            `validate:"email"`
		URL                   string            `validate:"url"`
		URI                   string            `validate:"uri"`
		Base64                string            `validate:"base64"`
		Contains              string            `validate:"contains=purpose"`
		ContainsAny           string            `validate:"containsany=!@#$"`
		StartsWith            string            `validate:"startswith=start"`
		EndsWith              string            `validate:"endswith=end"`
		StartsNotWith         string            `validate:"startsnotwith=start"`
		EndsNotWith           string            `validate:"endsnotwith=end"`
		Excludes              string            `validate:"excludes=text"`
		ExcludesAll           string            `validate:"excludesall=!@#$"`
		ExcludesRune          string            `validate:"excludesrune=☻"`
		ISBN                  string            `validate:"isbn"`
		ISBN10                string            `validate:"isbn10"`
		ISBN13                string            `validate:"isbn13"`
		ISSN                  string            `validate:"issn"`
		URN                   string            `validate:"urn_rfc2141"`
		UUID                  string            `validate:"uuid"`
		UUID3                 string            `validate:"uuid3"`
		UUID4                 string            `validate:"uuid4"`
		UUID5                 string            `validate:"uuid5"`
		UUID7                 string            `validate:"uuid7"`
		ULID                  string            `validate:"ulid"`
		ASCII                 string            `validate:"ascii"`
		PrintableASCII        string            `validate:"printascii"`
		MultiByte             string            `validate:"multibyte"`
		DataURI               string            `validate:"datauri"`
		Latitude              string            `validate:"latitude"`
		Longitude             string            `validate:"longitude"`
		SSN                   string            `validate:"ssn"`
		IP                    string            `validate:"ip"`
		IPv4                  string            `validate:"ipv4"`
		IPv6                  string            `validate:"ipv6"`
		CIDR                  string            `validate:"cidr"`
		CIDRv4                string            `validate:"cidrv4"`
		CIDRv6                string            `validate:"cidrv6"`
		TCPAddr               string            `validate:"tcp_addr"`
		TCPAddrv4             string            `validate:"tcp4_addr"`
		TCPAddrv6             string            `validate:"tcp6_addr"`
		UDPAddr               string            `validate:"udp_addr"`
		UDPAddrv4             string            `validate:"udp4_addr"`
		UDPAddrv6             string            `validate:"udp6_addr"`
		IPAddr                string            `validate:"ip_addr"`
		IPAddrv4              string            `validate:"ip4_addr"`
		IPAddrv6              string            `validate:"ip6_addr"`
		UinxAddr              string            `validate:"unix_addr"` // can't fail from within Go's net package currently, but maybe in the future
		MAC                   string            `validate:"mac"`
		FQDN                  string            `validate:"fqdn"`
		IsColor               string            `validate:"iscolor"`
		StrPtrMinLen          *string           `validate:"min=10"`
		StrPtrMaxLen          *string           `validate:"max=1"`
		StrPtrLen             *string           `validate:"len=2"`
		StrPtrLt              *string           `validate:"lt=1"`
		StrPtrLte             *string           `validate:"lte=1"`
		StrPtrGt              *string           `validate:"gt=10"`
		StrPtrGte             *string           `validate:"gte=10"`
		OneOfString           string            `validate:"oneof=red green"`
		OneOfInt              int               `validate:"oneof=5 63"`
		UniqueSlice           []string          `validate:"unique"`
		UniqueArray           [3]string         `validate:"unique"`
		UniqueMap             map[string]string `validate:"unique"`
		JSONString            string            `validate:"json"`
		JWTString             string            `validate:"jwt"`
		LowercaseString       string            `validate:"lowercase"`
		UppercaseString       string            `validate:"uppercase"`
		Datetime              string            `validate:"datetime=2006-01-02"`
		Timezone              string            `validate:"timezone"`
		PostCode              string            `validate:"postcode_iso3166_alpha2=SG"`
		PostCodeCountry       string
		PostCodeByField       string        `validate:"postcode_iso3166_alpha2_field=PostCodeCountry"`
		BooleanString         string        `validate:"boolean"`
		Image                 string        `validate:"image"`
		MIMEType              string        `validate:"mimetype=image/png"`
		CveString             string        `validate:"cve"`
		MinDuration           time.Duration `validate:"min=1h30m,max=2h"`
		MaxDuration           time.Duration `validate:"min=1h30m,max=2h"`
		ValidateFn            Foo           `validate:"validateFn=IsBar"`
	}

	var test Test

	test.Inner.EqCSFieldString = "1234"
	test.Inner.GtCSFieldString = "1234"
	test.Inner.GteCSFieldString = "1234"
	test.Inner.RequiredUnless = "1234"
	test.Inner.RequiredWith = "1234"
	test.Inner.RequiredWithAll = "1234"
	test.Inner.ExcludedIf = "abcd"
	test.Inner.ExcludedUnless = "1234"
	test.Inner.ExcludedWith = "1234"
	test.Inner.ExcludedWithAll = "1234"

	test.ExcludedIf = "1234"
	test.ExcludedUnless = "1234"
	test.ExcludedWith = "1234"
	test.ExcludedWithAll = "1234"
	test.ExcludedWithout = "1234"
	test.ExcludedWithoutAll = "1234"

	test.MaxString = "1234"
	test.MaxNumber = 2000
	test.MaxMultiple = make([]string, 9)

	test.LtString = "1234"
	test.LtNumber = 6
	test.LtMultiple = make([]string, 3)
	test.LtTime = time.Now().Add(time.Hour * 24)

	test.LteString = "1234"
	test.LteNumber = 6
	test.LteMultiple = make([]string, 3)
	test.LteTime = time.Now().Add(time.Hour * 24)

	test.LtFieldString = "12345"
	test.LteFieldString = "12345"

	test.LtCSFieldString = "1234"
	test.LteCSFieldString = "1234"

	test.AlphaString = "abc3"
	test.AlphanumString = "abc3!"
	test.NumericString = "12E.00"
	test.NumberString = "12E"

	test.Excludes = "this is some test text"
	test.ExcludesAll = "This is Great!"
	test.ExcludesRune = "Love it ☻"
	test.StartsWith = "end"
	test.EndsWith = "start"
	test.StartsNotWith = "start value"
	test.EndsNotWith = "value end"

	test.ASCII = "ｶﾀｶﾅ"
	test.PrintableASCII = "ｶﾀｶﾅ"

	test.MultiByte = "1234feerf"

	test.LowercaseString = "ABCDEFG"
	test.UppercaseString = "abcdefg"

	s := "toolong"
	test.StrPtrMaxLen = &s
	test.StrPtrLen = &s

	test.UniqueSlice = []string{"1234", "1234"}
	test.UniqueMap = map[string]string{"key1": "1234", "key2": "1234"}
	test.Datetime = "2008-Feb-01"
	test.Timezone = "abc"
	test.BooleanString = "A"
	test.CveString = "A"

	test.MinDuration = 1 * time.Hour
	test.MaxDuration = 3 * time.Hour

	test.Inner.RequiredIf = "abcd"

	err = validate.Struct(test)
	NotEqual(t, err, nil)

	errs, ok := err.(validator.ValidationErrors)
	Equal(t, ok, true)

	tests := []struct {
		ns       string
		expected string
	}{
		{
			ns:       "Test.IsColor",
			expected: "IsColor düzgün rəng olmalıdır",
		},
		{
			ns:       "Test.MAC",
			expected: "MAC tərkibində düzgün MAC ünvanı olmalıdır",
		},
		{
			ns:       "Test.FQDN",
			expected: "FQDN düzgün FQDN olmalıdır",
		},
		{
			ns:       "Test.IPAddr",
			expected: "IPAddr həll edilə bilən IP ünvanı olmalıdır",
		},
		{
			ns:       "Test.IPAddrv4",
			expected: "IPAddrv4 həll edilə bilən IPv4 ünvanı olmalıdır",
		},
		{
			ns:       "Test.IPAddrv6",
			expected: "IPAddrv6 həll edilə bilən IPv6 ünvanı olmalıdır",
		},
		{
			ns:       "Test.UDPAddr",
			expected: "UDPAddr düzgün UDP ünvanı olmalıdır",
		},
		{
			ns:       "Test.UDPAddrv4",
			expected: "UDPAddrv4 düzgün IPv4 UDP ünvanı olmalıdır",
		},
		{
			ns:       "Test.UDPAddrv6",
			expected: "UDPAddrv6 düzgün IPv6 UDP ünvanı olmalıdır",
		},
		{
			ns:       "Test.TCPAddr",
			expected: "TCPAddr düzgün TCP ünvanı olmalıdır",
		},
		{
			ns:       "Test.TCPAddrv4",
			expected: "TCPAddrv4 düzgün IPv4 TCP ünvanı olmalıdır",
		},
		{
			ns:       "Test.TCPAddrv6",
			expected: "TCPAddrv6 düzgün IPv6 TCP ünvanı olmalıdır",
		},
		{
			ns:       "Test.CIDR",
			expected: "CIDR tərkibində düzgün CIDR yazılışı olmalıdır",
		},
		{
			ns:       "Test.CIDRv4",
			expected: "CIDRv4 tərkibində IPv4 ünvanı üçün düzgün CIDR yazılışı olmalıdır",
		},
		{
			ns:       "Test.CIDRv6",
			expected: "CIDRv6 tərkibində IPv6 ünvanı üçün düzgün CIDR yazılışı olmalıdır",
		},
		{
			ns:       "Test.SSN",
			expected: "SSN düzgün SSN nömrəsi olmalıdır",
		},
		{
			ns:       "Test.IP",
			expected: "IP düzgün IP ünvanı olmalıdır",
		},
		{
			ns:       "Test.IPv4",
			expected: "IPv4 düzgün IPv4 ünvanı olmalıdır",
		},
		{
			ns:       "Test.IPv6",
			expected: "IPv6 düzgün IPv6 ünvanı olmalıdır",
		},
		{
			ns:       "Test.DataURI",
			expected: "DataURI tərkibində düzgün Data URI olmalıdır",
		},
		{
			ns:       "Test.Latitude",
			expected: "Latitude tərkibində düzgün enlik koordinatları olmalıdır",
		},
		{
			ns:       "Test.Longitude",
			expected: "Longitude tərkibində düzgün uzunluq koordinatları olmalıdır",
		},
		{
			ns:       "Test.MultiByte",
			expected: "MultiByte tərkibində çoxbaytlı simvollar olmalıdır",
		},
		{
			ns:       "Test.ASCII",
			expected: "ASCII tərkibində yalnız ASCII simvolları olmalıdır",
		},
		{
			ns:       "Test.PrintableASCII",
			expected: "PrintableASCII tərkibində yalnız çap edilə bilən ASCII simvolları olmalıdır",
		},
		{
			ns:       "Test.UUID",
			expected: "UUID düzgün UUID olmalıdır",
		},
		{
			ns:       "Test.UUID3",
			expected: "UUID3 düzgün 3-cü versiya UUID olmalıdır",
		},
		{
			ns:       "Test.UUID4",
			expected: "UUID4 düzgün 4-cü versiya UUID olmalıdır",
		},
		{
			ns:       "Test.UUID5",
			expected: "UUID5 düzgün 5-ci versiya UUID olmalıdır",
		},
		{
			ns:       "Test.UUID7",
			expected: "UUID7 düzgün 7-ci versiya UUID olmalıdır",
		},
		{
			ns:       "Test.ULID",
			expected: "ULID düzgün ULID olmalıdır",
		},
		{
			ns:       "Test.ISBN",
			expected: "ISBN düzgün ISBN nömrəsi olmalıdır",
		},
		{
			ns:       "Test.ISBN10",
			expected: "ISBN10 düzgün ISBN-10 nömrəsi olmalıdır",
		},
		{
			ns:       "Test.ISBN13",
			expected: "ISBN13 düzgün ISBN-13 nömrəsi olmalıdır",
		},
		{
			ns:       "Test.ISSN",
			expected: "ISSN düzgün ISSN nömrəsi olmalıdır",
		},
		{
			ns:       "Test.URN",
			expected: "URN düzgün RFC 2141 URN olmalıdır",
		},
		{
			ns:       "Test.Excludes",
			expected: "Excludes tərkibində 'text' mətni ola bilməz",
		},
		{
			ns:       "Test.ExcludesAll",
			expected: "ExcludesAll tərkibində '!@#$' simvollarından heç biri ola bilməz",
		},
		{
			ns:       "Test.ExcludesRune",
			expected: "ExcludesRune tərkibində '☻' ola bilməz",
		},
		{
			ns:       "Test.ContainsAny",
			expected: "ContainsAny tərkibində '!@#$' simvollarından ən azı biri olmalıdır",
		},
		{
			ns:       "Test.Contains",
			expected: "Contains tərkibində 'purpose' mətni olmalıdır",
		},
		{
			ns:       "Test.StartsWith",
			expected: "StartsWith 'start' ilə başlamalıdır",
		},
		{
			ns:       "Test.EndsWith",
			expected: "EndsWith 'end' ilə bitməlidir",
		},
		{
			ns:       "Test.StartsNotWith",
			expected: "StartsNotWith 'start' ilə başlamamalıdır",
		},
		{
			ns:       "Test.EndsNotWith",
			expected: "EndsNotWith 'end' ilə bitməməlidir",
		},
		{
			ns:       "Test.Base64",
			expected: "Base64 düzgün Base64 sətri olmalıdır",
		},
		{
			ns:       "Test.Email",
			expected: "Email düzgün e-poçt ünvanı olmalıdır",
		},
		{
			ns:       "Test.URL",
			expected: "URL düzgün URL olmalıdır",
		},
		{
			ns:       "Test.URI",
			expected: "URI düzgün URI olmalıdır",
		},
		{
			ns:       "Test.RGBColorString",
			expected: "RGBColorString düzgün RGB rəngi olmalıdır",
		},
		{
			ns:       "Test.RGBAColorString",
			expected: "RGBAColorString düzgün RGBA rəngi olmalıdır",
		},
		{
			ns:       "Test.HSLColorString",
			expected: "HSLColorString düzgün HSL rəngi olmalıdır",
		},
		{
			ns:       "Test.HSLAColorString",
			expected: "HSLAColorString düzgün HSLA rəngi olmalıdır",
		},
		{
			ns:       "Test.HexadecimalString",
			expected: "HexadecimalString düzgün onaltılıq ədəd olmalıdır",
		},
		{
			ns:       "Test.HexColorString",
			expected: "HexColorString düzgün HEX rəngi olmalıdır",
		},
		{
			ns:       "Test.NumberString",
			expected: "NumberString düzgün ədəd olmalıdır",
		},
		{
			ns:       "Test.NumericString",
			expected: "NumericString düzgün ədədi dəyər olmalıdır",
		},
		{
			ns:       "Test.AlphanumString",
			expected: "AlphanumString yalnız hərf və rəqəmlərdən ibarət ola bilər",
		},
		{
			ns:       "Test.AlphaString",
			expected: "AlphaString yalnız hərflərdən ibarət ola bilər",
		},
		{
			ns:       "Test.AlphaSpaceString",
			expected: "AlphaSpaceString yalnız hərf və boşluqlardan ibarət ola bilər",
		},
		{
			ns:       "Test.AlphaNumSpaceString",
			expected: "AlphaNumSpaceString yalnız hərf, rəqəm və boşluqlardan ibarət ola bilər",
		},
		{
			ns:       "Test.AlphaUnicodeString",
			expected: "AlphaUnicodeString yalnız Unicode hərflərindən ibarət ola bilər",
		},
		{
			ns:       "Test.AlphaNumUnicodeString",
			expected: "AlphaNumUnicodeString yalnız Unicode hərf və rəqəmlərindən ibarət ola bilər",
		},
		{
			ns:       "Test.LtFieldString",
			expected: "LtFieldString MaxString dəyərindən kiçik olmalıdır",
		},
		{
			ns:       "Test.LteFieldString",
			expected: "LteFieldString MaxString dəyərindən kiçik və ya ona bərabər olmalıdır",
		},
		{
			ns:       "Test.GtFieldString",
			expected: "GtFieldString MaxString dəyərindən böyük olmalıdır",
		},
		{
			ns:       "Test.GteFieldString",
			expected: "GteFieldString MaxString dəyərindən böyük və ya ona bərabər olmalıdır",
		},
		{
			ns:       "Test.NeFieldString",
			expected: "NeFieldString EqFieldString dəyərinə bərabər ola bilməz",
		},
		{
			ns:       "Test.LtCSFieldString",
			expected: "LtCSFieldString Inner.LtCSFieldString dəyərindən kiçik olmalıdır",
		},
		{
			ns:       "Test.LteCSFieldString",
			expected: "LteCSFieldString Inner.LteCSFieldString dəyərindən kiçik və ya ona bərabər olmalıdır",
		},
		{
			ns:       "Test.GtCSFieldString",
			expected: "GtCSFieldString Inner.GtCSFieldString dəyərindən böyük olmalıdır",
		},
		{
			ns:       "Test.GteCSFieldString",
			expected: "GteCSFieldString Inner.GteCSFieldString dəyərindən böyük və ya ona bərabər olmalıdır",
		},
		{
			ns:       "Test.NeCSFieldString",
			expected: "NeCSFieldString Inner.NeCSFieldString dəyərinə bərabər ola bilməz",
		},
		{
			ns:       "Test.EqCSFieldString",
			expected: "EqCSFieldString Inner.EqCSFieldString dəyərinə bərabər olmalıdır",
		},
		{
			ns:       "Test.EqFieldString",
			expected: "EqFieldString MaxString dəyərinə bərabər olmalıdır",
		},
		{
			ns:       "Test.GteString",
			expected: "GteString uzunluğu ən azı 3 simvol olmalıdır",
		},
		{
			ns:       "Test.GteNumber",
			expected: "GteNumber 5,56 və ya daha böyük olmalıdır",
		},
		{
			ns:       "Test.GteMultiple",
			expected: "GteMultiple tərkibində ən azı 2 element olmalıdır",
		},
		{
			ns:       "Test.GteTime",
			expected: "GteTime cari tarix və vaxtdan sonra və ya ona bərabər olmalıdır",
		},
		{
			ns:       "Test.GtString",
			expected: "GtString uzunluğu 3 simvol həddindən çox olmalıdır",
		},
		{
			ns:       "Test.GtNumber",
			expected: "GtNumber 5,56 dəyərindən böyük olmalıdır",
		},
		{
			ns:       "Test.GtMultiple",
			expected: "GtMultiple tərkibində 2 element həddindən çox olmalıdır",
		},
		{
			ns:       "Test.GtTime",
			expected: "GtTime cari tarix və vaxtdan sonra olmalıdır",
		},
		{
			ns:       "Test.LteString",
			expected: "LteString uzunluğu ən çox 3 simvol olmalıdır",
		},
		{
			ns:       "Test.LteNumber",
			expected: "LteNumber 5,56 və ya daha kiçik olmalıdır",
		},
		{
			ns:       "Test.LteMultiple",
			expected: "LteMultiple tərkibində ən çox 2 element olmalıdır",
		},
		{
			ns:       "Test.LteTime",
			expected: "LteTime cari tarix və vaxtdan əvvəl və ya ona bərabər olmalıdır",
		},
		{
			ns:       "Test.LtString",
			expected: "LtString uzunluğu 3 simvol həddindən az olmalıdır",
		},
		{
			ns:       "Test.LtNumber",
			expected: "LtNumber 5,56 dəyərindən kiçik olmalıdır",
		},
		{
			ns:       "Test.LtMultiple",
			expected: "LtMultiple tərkibində 2 element həddindən az olmalıdır",
		},
		{
			ns:       "Test.LtTime",
			expected: "LtTime cari tarix və vaxtdan əvvəl olmalıdır",
		},
		{
			ns:       "Test.NeString",
			expected: "NeString  dəyərinə bərabər olmamalıdır",
		},
		{
			ns:       "Test.NeNumber",
			expected: "NeNumber 0.00 dəyərinə bərabər olmamalıdır",
		},
		{
			ns:       "Test.NeMultiple",
			expected: "NeMultiple 0 dəyərinə bərabər olmamalıdır",
		},
		{
			ns:       "Test.EqString",
			expected: "EqString 3 dəyərinə bərabər deyil",
		},
		{
			ns:       "Test.EqNumber",
			expected: "EqNumber 2.33 dəyərinə bərabər deyil",
		},
		{
			ns:       "Test.EqMultiple",
			expected: "EqMultiple 7 dəyərinə bərabər deyil",
		},
		{
			ns:       "Test.MaxString",
			expected: "MaxString uzunluğu ən çox 3 simvol olmalıdır",
		},
		{
			ns:       "Test.MaxNumber",
			expected: "MaxNumber 1.113,00 və ya daha kiçik olmalıdır",
		},
		{
			ns:       "Test.MaxMultiple",
			expected: "MaxMultiple tərkibində ən çox 7 element olmalıdır",
		},
		{
			ns:       "Test.MinString",
			expected: "MinString uzunluğu ən azı 1 simvol olmalıdır",
		},
		{
			ns:       "Test.MinNumber",
			expected: "MinNumber 1.113,00 və ya daha böyük olmalıdır",
		},
		{
			ns:       "Test.MinMultiple",
			expected: "MinMultiple tərkibində ən azı 7 element olmalıdır",
		},
		{
			ns:       "Test.LenString",
			expected: "LenString uzunluğu 1 simvol olmalıdır",
		},
		{
			ns:       "Test.LenNumber",
			expected: "LenNumber 1.113,00 dəyərinə bərabər olmalıdır",
		},
		{
			ns:       "Test.LenMultiple",
			expected: "LenMultiple tərkibində 7 element olmalıdır",
		},
		{
			ns:       "Test.RequiredString",
			expected: "RequiredString mütləq doldurulmalıdır",
		},
		{
			ns:       "Test.RequiredIf",
			expected: "RequiredIf mütləq doldurulmalıdır",
		},
		{
			ns:       "Test.RequiredNumber",
			expected: "RequiredNumber mütləq doldurulmalıdır",
		},
		{
			ns:       "Test.RequiredMultiple",
			expected: "RequiredMultiple mütləq doldurulmalıdır",
		},
		{
			ns:       "Test.RequiredUnless",
			expected: "RequiredUnless mütləq doldurulmalıdır",
		},
		{
			ns:       "Test.RequiredWith",
			expected: "RequiredWith mütləq doldurulmalıdır",
		},
		{
			ns:       "Test.RequiredWithAll",
			expected: "RequiredWithAll mütləq doldurulmalıdır",
		},
		{
			ns:       "Test.RequiredWithout",
			expected: "RequiredWithout mütləq doldurulmalıdır",
		},
		{
			ns:       "Test.RequiredWithoutAll",
			expected: "RequiredWithoutAll mütləq doldurulmalıdır",
		},
		{
			ns:       "Test.ExcludedIf",
			expected: "ExcludedIf doldurulmamalıdır",
		},
		{
			ns:       "Test.ExcludedUnless",
			expected: "ExcludedUnless doldurulmamalıdır",
		},
		{
			ns:       "Test.ExcludedWith",
			expected: "ExcludedWith doldurulmamalıdır",
		},
		{
			ns:       "Test.ExcludedWithAll",
			expected: "ExcludedWithAll doldurulmamalıdır",
		},
		{
			ns:       "Test.ExcludedWithout",
			expected: "ExcludedWithout doldurulmamalıdır",
		},
		{
			ns:       "Test.ExcludedWithoutAll",
			expected: "ExcludedWithoutAll doldurulmamalıdır",
		},
		{
			ns:       "Test.StrPtrMinLen",
			expected: "StrPtrMinLen uzunluğu ən azı 10 simvol olmalıdır",
		},
		{
			ns:       "Test.StrPtrMaxLen",
			expected: "StrPtrMaxLen uzunluğu ən çox 1 simvol olmalıdır",
		},
		{
			ns:       "Test.StrPtrLen",
			expected: "StrPtrLen uzunluğu 2 simvol olmalıdır",
		},
		{
			ns:       "Test.StrPtrLt",
			expected: "StrPtrLt uzunluğu 1 simvol həddindən az olmalıdır",
		},
		{
			ns:       "Test.StrPtrLte",
			expected: "StrPtrLte uzunluğu ən çox 1 simvol olmalıdır",
		},
		{
			ns:       "Test.StrPtrGt",
			expected: "StrPtrGt uzunluğu 10 simvol həddindən çox olmalıdır",
		},
		{
			ns:       "Test.StrPtrGte",
			expected: "StrPtrGte uzunluğu ən azı 10 simvol olmalıdır",
		},
		{
			ns:       "Test.OneOfString",
			expected: "OneOfString bunlardan biri olmalıdır: [red green]",
		},
		{
			ns:       "Test.OneOfInt",
			expected: "OneOfInt bunlardan biri olmalıdır: [5 63]",
		},
		{
			ns:       "Test.UniqueSlice",
			expected: "UniqueSlice yalnız unikal dəyərlərdən ibarət olmalıdır",
		},
		{
			ns:       "Test.UniqueArray",
			expected: "UniqueArray yalnız unikal dəyərlərdən ibarət olmalıdır",
		},
		{
			ns:       "Test.UniqueMap",
			expected: "UniqueMap yalnız unikal dəyərlərdən ibarət olmalıdır",
		},
		{
			ns:       "Test.JSONString",
			expected: "JSONString düzgün JSON sətri olmalıdır",
		},
		{
			ns:       "Test.JWTString",
			expected: "JWTString düzgün JWT sətri olmalıdır",
		},
		{
			ns:       "Test.LowercaseString",
			expected: "LowercaseString kiçik hərflərlə yazılmalıdır",
		},
		{
			ns:       "Test.UppercaseString",
			expected: "UppercaseString böyük hərflərlə yazılmalıdır",
		},
		{
			ns:       "Test.Datetime",
			expected: "Datetime 2006-01-02 formatına uyğun deyil",
		},
		{
			ns:       "Test.Timezone",
			expected: "Timezone düzgün saat qurşağı olmalıdır",
		},
		{
			ns:       "Test.PostCode",
			expected: "PostCode SG ölkəsinin poçt indeksi formatına uyğun deyil",
		},
		{
			ns:       "Test.PostCodeByField",
			expected: "PostCodeByField PostCodeCountry sahəsindəki ölkənin poçt indeksi formatına uyğun deyil",
		},
		{
			ns:       "Test.BooleanString",
			expected: "BooleanString düzgün məntiqi (boolean) dəyər olmalıdır",
		},
		{
			ns:       "Test.Image",
			expected: "Image düzgün şəkil olmalıdır",
		},
		{
			ns:       "Test.MIMEType",
			expected: "MIMEType düzgün MIME tipi olmalıdır",
		},
		{
			ns:       "Test.CveString",
			expected: "CveString düzgün CVE identifikatoru olmalıdır",
		},
		{
			ns:       "Test.MinDuration",
			expected: "MinDuration 1h30m və ya daha böyük olmalıdır",
		},
		{
			ns:       "Test.MaxDuration",
			expected: "MaxDuration 2h və ya daha kiçik olmalıdır",
		},
		{
			ns:       "Test.ValidateFn",
			expected: "ValidateFn düzgün obyekt olmalıdır",
		},
	}

	for _, tt := range tests {
		var fe validator.FieldError

		for _, e := range errs {
			if tt.ns == e.Namespace() {
				fe = e
				break
			}
		}

		NotEqual(t, fe, nil)
		Equal(t, tt.expected, fe.Translate(trans))
	}
}

func TestDefaultTranslationsPreserveCustomMessages(t *testing.T) {
	keys := []string{"required", "lt-datetime", "lte-datetime", "gt-datetime", "gte-datetime"}
	for _, tag := range []string{"len", "min", "max", "lt", "lte", "gt", "gte"} {
		keys = append(keys, tag+"-string", tag+"-number", tag+"-items")
		testCardinalConflicts(t, tag+"-items-item")
		testCardinalConflicts(t, tag+"-string-character")
	}

	for _, key := range keys {
		t.Run(key, func(t *testing.T) {
			locale := azerbaijani.New()
			trans, _ := ut.New(locale, locale).GetTranslator("az")
			const custom = "Xüsusi mesaj"
			Equal(t, trans.Add(key, custom, false), nil)
			checkTranslationConflict(t, trans)
			message, err := trans.T(key)
			Equal(t, err, nil)
			Equal(t, message, custom)
		})
	}
}

func testCardinalConflicts(t *testing.T, key string) {
	for _, tc := range []struct {
		rule  locales.PluralRule
		count float64
	}{
		{locales.PluralRuleOne, 1},
		{locales.PluralRuleOther, 2},
	} {
		t.Run(key+"/"+tc.rule.String(), func(t *testing.T) {
			locale := azerbaijani.New()
			trans, _ := ut.New(locale, locale).GetTranslator("az")
			Equal(t, trans.AddCardinal(key, "{0} vahid", tc.rule, false), nil)
			checkTranslationConflict(t, trans)
			message, err := trans.C(key, tc.count, 0, "X")
			Equal(t, err, nil)
			Equal(t, message, "X vahid")
		})
	}
}

func checkTranslationConflict(t *testing.T, trans ut.Translator) {
	t.Helper()
	err := RegisterDefaultTranslations(validator.New(), trans)
	if _, ok := err.(*ut.ErrConflictingTranslation); !ok {
		t.Fatalf("expected translation conflict, got %v", err)
	}
}
