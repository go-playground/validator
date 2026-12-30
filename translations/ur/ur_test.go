package ur

import (
	"testing"
	"time"

	. "github.com/go-playground/assert/v2"
	urdu "github.com/go-playground/locales/ur"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
)

type Foo struct{}

func (Foo) IsBar() bool { return false }

func TestTranslations(t *testing.T) {
	urd := urdu.New()
	uni := ut.New(urd, urd)
	trans, _ := uni.GetTranslator("ur")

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
			expected: "IsColor ایک درست رنگ ہونا چاہیے",
		},
		{
			ns:       "Test.MAC",
			expected: "MAC میں ایک درست MAC ایڈریس ہونا چاہیے",
		},
		{
			ns:       "Test.FQDN",
			expected: "FQDN ایک درست FQDN ہونا چاہیے",
		},
		{
			ns:       "Test.IPAddr",
			expected: "IPAddr ایک قابل حل IP ایڈریس ہونا چاہیے",
		},
		{
			ns:       "Test.IPAddrv4",
			expected: "IPAddrv4 ایک قابل حل IPv4 ایڈریس ہونا چاہیے",
		},
		{
			ns:       "Test.IPAddrv6",
			expected: "IPAddrv6 ایک قابل حل IPv6 ایڈریس ہونا چاہیے",
		},
		{
			ns:       "Test.UDPAddr",
			expected: "UDPAddr ایک درست UDP ایڈریس ہونا چاہیے",
		},
		{
			ns:       "Test.UDPAddrv4",
			expected: "UDPAddrv4 ایک درست IPv4 UDP ایڈریس ہونا چاہیے",
		},
		{
			ns:       "Test.UDPAddrv6",
			expected: "UDPAddrv6 ایک درست IPv6 UDP ایڈریس ہونا چاہیے",
		},
		{
			ns:       "Test.TCPAddr",
			expected: "TCPAddr ایک درست TCP ایڈریس ہونا چاہیے",
		},
		{
			ns:       "Test.TCPAddrv4",
			expected: "TCPAddrv4 ایک درست IPv4 TCP ایڈریس ہونا چاہیے",
		},
		{
			ns:       "Test.TCPAddrv6",
			expected: "TCPAddrv6 ایک درست IPv6 TCP ایڈریس ہونا چاہیے",
		},
		{
			ns:       "Test.CIDR",
			expected: "CIDR میں ایک درست CIDR نوٹیشن ہونا ضروری ہے",
		},
		{
			ns:       "Test.CIDRv4",
			expected: "CIDRv4 میں IPv4 ایڈریس کے لیے ایک درست CIDR نوٹیشن ہونا چاہیے",
		},
		{
			ns:       "Test.CIDRv6",
			expected: "CIDRv6 میں IPv6 ایڈریس کے لیے ایک درست CIDR نوٹیشن ہونا چاہیے",
		},
		{
			ns:       "Test.SSN",
			expected: "SSN ایک درست SSN نمبر ہونا چاہیے",
		},
		{
			ns:       "Test.IP",
			expected: "IP ایک درست IP ایڈریس ہونا چاہیے",
		},
		{
			ns:       "Test.IPv4",
			expected: "IPv4 ایک درست IPv4 ایڈریس ہونا چاہیے",
		},
		{
			ns:       "Test.IPv6",
			expected: "IPv6 ایک درست IPv6 ایڈریس ہونا چاہیے",
		},
		{
			ns:       "Test.DataURI",
			expected: "DataURI میں ایک درست ڈیٹا URI ہونا ضروری ہے",
		},
		{
			ns:       "Test.Latitude",
			expected: "Latitude میں درست عرض البلد کوآرڈینیٹ ہونا چاہیے",
		},
		{
			ns:       "Test.Longitude",
			expected: "Longitude میں ایک درست طول البلد کوآرڈینیٹ ہونا چاہیے",
		},
		{
			ns:       "Test.MultiByte",
			expected: "MultiByte میں ملٹی بائٹ حروف ہونے چاہئیں",
		},
		{
			ns:       "Test.ASCII",
			expected: "ASCII میں صرف ASCII حروف ہونے چاہئیں",
		},
		{
			ns:       "Test.PrintableASCII",
			expected: "PrintableASCII میں صرف پرنٹ ایبل ASCII حروف ہونے چاہئیں",
		},
		{
			ns:       "Test.UUID",
			expected: "UUID ایک درست UUID ہونا چاہیے",
		},
		{
			ns:       "Test.UUID3",
			expected: "UUID3 ایک درست ورژن 3 UUID ہونا چاہیے",
		},
		{
			ns:       "Test.UUID4",
			expected: "UUID4 ایک درست ورژن 4 UUID ہونا چاہیے",
		},
		{
			ns:       "Test.UUID5",
			expected: "UUID5 ایک درست ورژن 5 UUID ہونا چاہیے",
		},
		{
			ns:       "Test.ULID",
			expected: "ULID ایک درست ULID ہونا چاہیے",
		},
		{
			ns:       "Test.ISBN",
			expected: "ISBN ایک درست ISBN نمبر ہونا چاہیے",
		},
		{
			ns:       "Test.ISBN10",
			expected: "ISBN10 ایک درست ISBN-10 نمبر ہونا چاہیے",
		},
		{
			ns:       "Test.ISBN13",
			expected: "ISBN13 ایک درست ISBN-13 نمبر ہونا چاہیے",
		},
		{
			ns:       "Test.ISSN",
			expected: "ISSN ایک درست ISSN نمبر ہونا چاہیے",
		},
		{
			ns:       "Test.URN",
			expected: "URN ایک درست RFC 2141 URN ہونا چاہیے",
		},
		{
			ns:       "Test.Excludes",
			expected: "Excludes میں متن 'text' شامل نہیں ہو سکتا",
		},
		{
			ns:       "Test.ExcludesAll",
			expected: "ExcludesAll میں درج ذیل میں سے کوئی حرف نہیں ہو سکتا '!@#$'",
		},
		{
			ns:       "Test.ExcludesRune",
			expected: "ExcludesRune میں '☻' شامل نہیں ہو سکتا",
		},
		{
			ns:       "Test.ContainsAny",
			expected: "ContainsAny میں درج ذیل حروف میں سے کم از کم ایک '!@#$' ہونا چاہیے",
		},
		{
			ns:       "Test.Contains",
			expected: "Contains میں متن 'purpose' شامل ہونا چاہیے",
		},
		{
			ns:       "Test.StartsWith",
			expected: "StartsWith کا آغاز 'start' سے ہونا چاہیے",
		},
		{
			ns:       "Test.EndsWith",
			expected: "EndsWith کا اختتام 'end' کے ساتھ ہونا چاہیے",
		},
		{
			ns:       "Test.StartsNotWith",
			expected: "StartsNotWith کا آغاز 'start' سے نہیں ہونا چاہیے",
		},
		{
			ns:       "Test.EndsNotWith",
			expected: "EndsNotWith کا اختتام 'end' کے ساتھ نہیں ہونا چاہیے",
		},
		{
			ns:       "Test.Base64",
			expected: "Base64 ایک درست Base64 ااسٹرنگ ہونا چاہیے",
		},
		{
			ns:       "Test.Email",
			expected: "Email ایک درست ای میل ایڈریس ہونا چاہیے",
		},
		{
			ns:       "Test.URL",
			expected: "URL ایک درست URL ہونا چاہیے",
		},
		{
			ns:       "Test.URI",
			expected: "URI ایک درست URI ہونا چاہیے",
		},
		{
			ns:       "Test.RGBColorString",
			expected: "RGBColorString ایک درست RGB رنگ ہونا چاہیے",
		},
		{
			ns:       "Test.RGBAColorString",
			expected: "RGBAColorString ایک درست RGBA رنگ ہونا چاہیے",
		},
		{
			ns:       "Test.HSLColorString",
			expected: "HSLColorString ایک درست HSL رنگ ہونا چاہیے",
		},
		{
			ns:       "Test.HSLAColorString",
			expected: "HSLAColorString ایک درست HSLA رنگ ہونا چاہیے",
		},
		{
			ns:       "Test.HexadecimalString",
			expected: "HexadecimalString ایک درست ہیکساڈیسیمل ہونا چاہیے",
		},
		{
			ns:       "Test.HexColorString",
			expected: "HexColorString ایک درست HEX رنگ ہونا چاہیے",
		},
		{
			ns:       "Test.NumberString",
			expected: "NumberString ایک درست نمبر ہونا چاہیے",
		},
		{
			ns:       "Test.NumericString",
			expected: "NumericString ایک درست عددی مقدار ہونی چاہیے",
		},
		{
			ns:       "Test.AlphanumString",
			expected: "AlphanumString میں صرف حروف اور ہندسے ہو سکتے ہیں",
		},
		{
			ns:       "Test.AlphaString",
			expected: "AlphaString میں صرف حروفِ تہجی ہو سکتے ہیں",
		},
		{
			ns:       "Test.AlphaSpaceString",
			expected: "AlphaSpaceString میں صرف حروفِ تہجی اور خالی جگہ ہو سکتی ہے",
		},
		{
			ns:       "Test.AlphaNumSpaceString",
			expected: "AlphaNumSpaceString میں صرف حروف، ہندسے اور خالی جگہ ہو سکتی ہے",
		},
		{
			ns:       "Test.AlphaUnicodeString",
			expected: "AlphaUnicodeString میں صرف یونیکوڈ حروفِ تہجی ہو سکتے ہیں",
		},
		{
			ns:       "Test.AlphaNumUnicodeString",
			expected: "AlphaNumUnicodeString میں صرف یونیکوڈ حروف اور ہندسے ہو سکتے ہیں",
		},
		{
			ns:       "Test.LtFieldString",
			expected: "LtFieldString کو MaxString سے کم ہونا چاہیے",
		},
		{
			ns:       "Test.LteFieldString",
			expected: "LteFieldString کو MaxString سے کم یا اس کے برابر ہونا چاہیے",
		},
		{
			ns:       "Test.GtFieldString",
			expected: "GtFieldString کو MaxString سے بڑا ہونا چاہیے",
		},
		{
			ns:       "Test.GteFieldString",
			expected: "GteFieldString کو MaxString سے بڑا یا اس کے برابر ہونا چاہیے",
		},
		{
			ns:       "Test.NeFieldString",
			expected: "NeFieldString EqFieldString کے برابر نہیں ہو سکتا",
		},
		{
			ns:       "Test.LtCSFieldString",
			expected: "LtCSFieldString کو Inner.LtCSFieldString سے کم ہونا چاہیے",
		},
		{
			ns:       "Test.LteCSFieldString",
			expected: "LteCSFieldString کو Inner.LteCSFieldString سے کم یا اس کے برابر ہونا چاہیے",
		},
		{
			ns:       "Test.GtCSFieldString",
			expected: "GtCSFieldString کو Inner.GtCSFieldString سے بڑا ہونا چاہیے",
		},
		{
			ns:       "Test.GteCSFieldString",
			expected: "GteCSFieldString کو Inner.GteCSFieldString سے بڑا یا اس کے برابر ہونا چاہیے",
		},
		{
			ns:       "Test.NeCSFieldString",
			expected: "NeCSFieldString Inner.NeCSFieldString کے برابر نہیں ہو سکتا",
		},
		{
			ns:       "Test.EqCSFieldString",
			expected: "EqCSFieldString کو Inner.EqCSFieldString کے برابر ہونا چاہیے",
		},
		{
			ns:       "Test.EqFieldString",
			expected: "EqFieldString کو MaxString کے برابر ہونا چاہیے",
		},
		{
			ns:       "Test.GteString",
			expected: "GteString کی لمبائی کم از کم 3 حروف ہونی چاہیے",
		},
		{
			ns:       "Test.GteNumber",
			expected: "GteNumber کو 5.56 یا اس سے زیادہ ہونا چاہیے",
		},
		{
			ns:       "Test.GteMultiple",
			expected: "GteMultiple میں کم از کم 2 آئٹمز ہونا چاہیے",
		},
		{
			ns:       "Test.GteTime",
			expected: "GteTime موجودہ تاریخ اور وقت کے برابر یا اس کے بعد کا ہونا چاہیے",
		},
		{
			ns:       "Test.GtString",
			expected: "GtString کی لمبائی 3 حروف سے زیادہ ہونی چاہیے",
		},
		{
			ns:       "Test.GtNumber",
			expected: "GtNumber کو 5.56 سے بڑا ہونا چاہیے",
		},
		{
			ns:       "Test.GtMultiple",
			expected: "GtMultiple میں 2 آئٹمز سے زیادہ ہونا چاہیے",
		},
		{
			ns:       "Test.GtTime",
			expected: "GtTime موجودہ تاریخ اور وقت کے بعد کا ہونا چاہیے",
		},
		{
			ns:       "Test.LteString",
			expected: "LteString کی لمبائی زیادہ سے زیادہ 3 حروف ہونی چاہیے",
		},
		{
			ns:       "Test.LteNumber",
			expected: "LteNumber کو 5.56 یا اس سے کم ہونا چاہیے",
		},
		{
			ns:       "Test.LteMultiple",
			expected: "LteMultiple میں زیادہ سے زیادہ 2 آئٹمز ہونا چاہیے",
		},
		{
			ns:       "Test.LteTime",
			expected: "LteTime موجودہ تاریخ اور وقت کے برابر یا اس سے پہلے کا ہونا چاہیے",
		},
		{
			ns:       "Test.LtString",
			expected: "LtString کی لمبائی 3 حروف سے کم ہونی چاہیے",
		},
		{
			ns:       "Test.LtNumber",
			expected: "LtNumber کو 5.56 سے کم ہونا چاہیے",
		},
		{
			ns:       "Test.LtMultiple",
			expected: "LtMultiple میں 2 آئٹمز سے کم ہونا چاہیے",
		},
		{
			ns:       "Test.LtTime",
			expected: "LtTime موجودہ تاریخ اور وقت سے پہلے کا ہونا چاہیے",
		},
		{
			ns:       "Test.NeString",
			expected: "NeString کو  کے برابر نہیں ہونا چاہیے",
		},
		{
			ns:       "Test.NeNumber",
			expected: "NeNumber کو 0.00 کے برابر نہیں ہونا چاہیے",
		},
		{
			ns:       "Test.NeMultiple",
			expected: "NeMultiple کو 0 کے برابر نہیں ہونا چاہیے",
		},
		{
			ns:       "Test.EqString",
			expected: "EqString 3 کے برابر نہیں ہے",
		},
		{
			ns:       "Test.EqNumber",
			expected: "EqNumber 2.33 کے برابر نہیں ہے",
		},
		{
			ns:       "Test.EqMultiple",
			expected: "EqMultiple 7 کے برابر نہیں ہے",
		},
		{
			ns:       "Test.MaxString",
			expected: "MaxString کی لمبائی زیادہ سے زیادہ 3 حروف ہونی چاہیے",
		},
		{
			ns:       "Test.MaxNumber",
			expected: "MaxNumber کو 1,113.00 یا اس سے کم ہونا چاہیے",
		},
		{
			ns:       "Test.MaxMultiple",
			expected: "MaxMultiple میں زیادہ سے زیادہ 7 آئٹمز ہونا چاہیے",
		},
		{
			ns:       "Test.MinString",
			expected: "MinString کی لمبائی کم از کم 1 حرف ہونی چاہیے",
		},
		{
			ns:       "Test.MinNumber",
			expected: "MinNumber کو 1,113.00 یا اس سے زیادہ ہونا چاہیے",
		},
		{
			ns:       "Test.MinMultiple",
			expected: "MinMultiple میں کم از کم 7 آئٹمز ہونا چاہیے",
		},
		{
			ns:       "Test.LenString",
			expected: "LenString کی لمبائی 1 حرف ہونی چاہیے",
		},
		{
			ns:       "Test.LenNumber",
			expected: "LenNumber کو 1,113.00 کے برابر ہونا چاہیے",
		},
		{
			ns:       "Test.LenMultiple",
			expected: "LenMultiple میں 7 آئٹمز ہونا چاہیے",
		},
		{
			ns:       "Test.RequiredString",
			expected: "RequiredString ایک مطلوبہ فیلڈ ہے",
		},
		{
			ns:       "Test.RequiredIf",
			expected: "RequiredIf ایک مطلوبہ فیلڈ ہے",
		},
		{
			ns:       "Test.RequiredNumber",
			expected: "RequiredNumber ایک مطلوبہ فیلڈ ہے",
		},
		{
			ns:       "Test.RequiredMultiple",
			expected: "RequiredMultiple ایک مطلوبہ فیلڈ ہے",
		},
		{
			ns:       "Test.RequiredUnless",
			expected: "RequiredUnless ایک مطلوبہ فیلڈ ہے",
		},
		{
			ns:       "Test.RequiredWith",
			expected: "RequiredWith ایک مطلوبہ فیلڈ ہے",
		},
		{
			ns:       "Test.RequiredWithAll",
			expected: "RequiredWithAll ایک مطلوبہ فیلڈ ہے",
		},
		{
			ns:       "Test.RequiredWithout",
			expected: "RequiredWithout ایک مطلوبہ فیلڈ ہے",
		},
		{
			ns:       "Test.RequiredWithoutAll",
			expected: "RequiredWithoutAll ایک مطلوبہ فیلڈ ہے",
		},
		{
			ns:       "Test.ExcludedIf",
			expected: "ExcludedIf ایک خارج کردہ فیلڈ ہے",
		},
		{
			ns:       "Test.ExcludedUnless",
			expected: "ExcludedUnless ایک خارج کردہ فیلڈ ہے",
		},
		{
			ns:       "Test.ExcludedWith",
			expected: "ExcludedWith ایک خارج کردہ فیلڈ ہے",
		},
		{
			ns:       "Test.ExcludedWithAll",
			expected: "ExcludedWithAll ایک خارج کردہ فیلڈ ہے",
		},
		{
			ns:       "Test.ExcludedWithout",
			expected: "ExcludedWithout ایک خارج کردہ فیلڈ ہے",
		},
		{
			ns:       "Test.ExcludedWithoutAll",
			expected: "ExcludedWithoutAll ایک خارج کردہ فیلڈ ہے",
		},
		{
			ns:       "Test.StrPtrMinLen",
			expected: "StrPtrMinLen کی لمبائی کم از کم 10 حروف ہونی چاہیے",
		},
		{
			ns:       "Test.StrPtrMaxLen",
			expected: "StrPtrMaxLen کی لمبائی زیادہ سے زیادہ 1 حرف ہونی چاہیے",
		},
		{
			ns:       "Test.StrPtrLen",
			expected: "StrPtrLen کی لمبائی 2 حروف ہونی چاہیے",
		},
		{
			ns:       "Test.StrPtrLt",
			expected: "StrPtrLt کی لمبائی 1 حرف سے کم ہونی چاہیے",
		},
		{
			ns:       "Test.StrPtrLte",
			expected: "StrPtrLte کی لمبائی زیادہ سے زیادہ 1 حرف ہونی چاہیے",
		},
		{
			ns:       "Test.StrPtrGt",
			expected: "StrPtrGt کی لمبائی 10 حروف سے زیادہ ہونی چاہیے",
		},
		{
			ns:       "Test.StrPtrGte",
			expected: "StrPtrGte کی لمبائی کم از کم 10 حروف ہونی چاہیے",
		},
		{
			ns:       "Test.OneOfString",
			expected: "OneOfString کو [red green] میں سے ایک ہونا چاہیے",
		},
		{
			ns:       "Test.OneOfInt",
			expected: "OneOfInt کو [5 63] میں سے ایک ہونا چاہیے",
		},
		{
			ns:       "Test.UniqueSlice",
			expected: "UniqueSlice میں منفرد مقداریں ہونی چاہئیں",
		},
		{
			ns:       "Test.UniqueArray",
			expected: "UniqueArray میں منفرد مقداریں ہونی چاہئیں",
		},
		{
			ns:       "Test.UniqueMap",
			expected: "UniqueMap میں منفرد مقداریں ہونی چاہئیں",
		},
		{
			ns:       "Test.JSONString",
			expected: "JSONString ایک درست JSON ااسٹرنگ ہونا چاہیے",
		},
		{
			ns:       "Test.JWTString",
			expected: "JWTString ایک درست JWT ااسٹرنگ ہونا چاہیے",
		},
		{
			ns:       "Test.LowercaseString",
			expected: "LowercaseString چھوٹے حروف میں ہونا چاہیے",
		},
		{
			ns:       "Test.UppercaseString",
			expected: "UppercaseString بڑے حروف میں ہونا چاہیے",
		},
		{
			ns:       "Test.Datetime",
			expected: "Datetime 2006-01-02 فارمیٹ سے مماثل نہیں ہے",
		},
		{
			ns:       "Test.Timezone",
			expected: "Timezone ایک درست ٹائم زون ہونا چاہیے",
		},
		{
			ns:       "Test.PostCode",
			expected: "PostCode SG ملک کے پوسٹ کوڈ فارمیٹ سے مماثل نہیں ہے",
		},
		{
			ns:       "Test.PostCodeByField",
			expected: "PostCodeByField PostCodeCountry فیلڈ میں ملک کے پوسٹ کوڈ فارمیٹ سے مماثل نہیں ہے",
		},
		{
			ns:       "Test.BooleanString",
			expected: "BooleanString ایک درست بولین مقدار ہونی چاہیے",
		},
		{
			ns:       "Test.Image",
			expected: "Image ایک درست تصویر ہونی چاہیے",
		},
		{
			ns:       "Test.MIMEType",
			expected: "MIMEType ایک درست MIME قسم کا ہونا چاہیے",
		},
		{
			ns:       "Test.CveString",
			expected: "CveString ایک درست CVE شناخت کنندہ ہونا چاہیے",
		},
		{
			ns:       "Test.MinDuration",
			expected: "MinDuration کو 1h30m یا اس سے زیادہ ہونا چاہیے",
		},
		{
			ns:       "Test.MaxDuration",
			expected: "MaxDuration کو 2h یا اس سے کم ہونا چاہیے",
		},
		{
			ns:       "Test.ValidateFn",
			expected: "ValidateFn ایک درست آبجیکٹ ہونا چاہیے",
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
