package num

import "testing"

func TestParse(t *testing.T) {
	if v, err := Parse("2147483647"); err != nil || v != 2147483647 {
		t.Fatalf("largest value: got %d, %v", v, err)
	}
	// 4294967297 would wrap around to 1 with a plain int32() conversion
	for _, s := range []string{"2147483648", "4294967297", "-2147483649", "abc", ""} {
		if v, err := Parse(s); err == nil {
			t.Errorf("Parse(%q) = %d, want an error", s, v)
		}
	}
}
