package validator

import (
	"regexp"
	"strings"
	"testing"
)

// These tags are checked without a regex. Each must still agree with its regex when any byte of a valid value is
// changed, added, removed or moved.
func TestASCIITagsMatchPatterns(t *testing.T) {
	validate := New()
	for _, tt := range []struct{ tags, pattern, valid string }{
		{"e164", `^\+?[1-9]\d{7,14}$`, "+" + strings.Repeat("19", 4)},
		{"e164", `^\+?[1-9]\d{7,14}$`, strings.Repeat("9", 15)},
		{"uuid3", `^[0-9a-f]{8}-[0-9a-f]{4}-3[0-9a-f]{3}-[0-9a-f]{4}-[0-9a-f]{12}$`, "a987fbc9-4bed-3078-af07-9141ba07c9f3"},
		{"uuid4", `^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`, "a987fbc9-4bed-4078-af07-9141ba07c9f3"},
		{"uuid5", `^[0-9a-f]{8}-[0-9a-f]{4}-5[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`, "a987fbc9-4bed-5078-af07-9141ba07c9f3"},
		{"uuid7", `^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`, "a987fbc9-4bed-7078-af07-9141ba07c9f3"},
		{"uuid uuid_rfc4122", `^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`, "A987fbc9-4bEd-3078-aF07-9141bA07c9f3"},
		{"uuid3_rfc4122", `^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-3[0-9a-fA-F]{3}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`, "A987fbc9-4bEd-3078-aF07-9141bA07c9f3"},
		{"uuid4_rfc4122", `^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-4[0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$`, "A987fbc9-4bEd-4078-aF07-9141bA07c9f3"},
		{"uuid5_rfc4122", `^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-5[0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$`, "A987fbc9-4bEd-5078-aF07-9141bA07c9f3"},
		{"ulid", `^[0-7][A-HJKMNP-TV-Za-hjkmnp-tv-z0-9]{25}$`, "7" + strings.Repeat("zZ9a0", 5)},
		{"md4 md5 ripemd128 tiger128", `^[0-9a-f]{32}$`, strings.Repeat("09af", 8)},
		{"ripemd160 tiger160", `^[0-9a-f]{40}$`, strings.Repeat("09af", 10)},
		{"tiger192", `^[0-9a-f]{48}$`, strings.Repeat("09af", 12)},
		{"sha256", `^[0-9a-f]{64}$`, strings.Repeat("09af", 16)},
		{"sha384", `^[0-9a-f]{96}$`, strings.Repeat("09af", 24)},
		{"sha512", `^[0-9a-f]{128}$`, strings.Repeat("09af", 32)},
		{"mongodb", `^[0-9a-f]{24}$`, strings.Repeat("09af", 6)},
		{"eth_addr", `^0x[0-9a-fA-F]{40}$`, "0x" + strings.Repeat("09aF", 10)},
		{"ascii", "^[\x00-\x7F]*$", "foo\x00\x7f"},
		{"printascii", "^[\x20-\x7E]*$", " foo~"},
		{"multibyte", "^$|[^\x00-\x7F]", "a\xff"},
	} {
		re := regexp.MustCompile(tt.pattern)
		inputs := []string{tt.valid, tt.valid + "\n"}
		for i := range len(tt.valid) {
			swapped := []byte(tt.valid)
			swapped[0], swapped[i] = swapped[i], swapped[0]
			inputs = append(inputs, tt.valid[:i], string(swapped))
			for _, b := range []byte("/09:@AFGIZ[`afgilouz{-+xX ~\n\x00\x7f\x80\xff") {
				changed := []byte(tt.valid)
				changed[i] = b
				inputs = append(inputs, string(changed), tt.valid[:i]+string(changed[i:i+1])+tt.valid[i:])
			}
		}
		for _, tag := range strings.Fields(tt.tags) {
			for _, s := range inputs {
				if got, want := validate.Var(s, tag) == nil, re.MatchString(s) || s == tt.valid; got != want {
					t.Errorf("%s: %q is %v, want %v", tag, s, got, want)
				}
			}
		}
	}
}
