package links

import "testing"

func TestNumbersThereAndBack(t *testing.T) {
	for _, n := range []int64{0, 1, 61, 62, 63, 3843, 3844, 1_000_000, 131_000_000, 1 << 50} {
		code := FromNumber(n)
		if back, ok := ToNumber(code); !ok || back != n {
			t.Errorf("%d became %q, and then %d", n, code, back)
		}
	}
	if code := FromNumber(1_000_000); code != "4C92" {
		t.Errorf("1,000,000 is %q", code)
	}
}

func TestNotACode(t *testing.T) {
	for _, code := range []string{"", "favicon.ico", "no-dash", "waytoolongforacode", "é"} {
		if n, ok := ToNumber(code); ok {
			t.Errorf("%q became %d", code, n)
		}
	}
}
