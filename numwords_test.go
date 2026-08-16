package numwords

import "testing"

func TestIntToWords(t *testing.T) {
	cases := []struct {
		n    int64
		want string
	}{
		{0, "zero"},
		{7, "seven"},
		{13, "thirteen"},
		{20, "twenty"},
		{45, "forty-five"},
		{100, "one hundred"},
		{123, "one hundred twenty-three"},
		{1000, "one thousand"},
		{1234, "one thousand two hundred thirty-four"},
		{1000000, "one million"},
		{1234567, "one million two hundred thirty-four thousand five hundred sixty-seven"},
	}
	for _, c := range cases {
		got, err := IntToWords(c.n)
		if err != nil {
			t.Fatalf("IntToWords(%d) err=%v", c.n, err)
		}
		if got != c.want {
			t.Errorf("IntToWords(%d)=%q want %q", c.n, got, c.want)
		}
	}
	if _, err := IntToWords(-1); err == nil {
		t.Error("expected error for negative number")
	}
}
