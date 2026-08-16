package numwords

import (
	"fmt"
	"strings"
)

var ones = []string{"", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine"}
var teens = []string{"ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen"}
var tens = []string{"", "", "twenty", "thirty", "forty", "fifty", "sixty", "seventy", "eighty", "ninety"}

// 把 0-999 转成英文，空串表示零。
func under1000(n int) string {
	if n == 0 {
		return ""
	}
	var parts []string
	h := n / 100
	if h > 0 {
		parts = append(parts, ones[h], "hundred")
	}
	n %= 100
	if n >= 20 {
		t := n / 10
		// 二十以上的整十直接写 twenty/thirty，带个位时按英文习惯用连字符：twenty-three
		if n%10 == 0 {
			parts = append(parts, tens[t])
		} else {
			parts = append(parts, tens[t]+"-"+ones[n%10])
		}
		n = 0
	} else if n >= 10 {
		parts = append(parts, teens[n-10])
	} else if n > 0 {
		parts = append(parts, ones[n])
	}
	return strings.Join(parts, " ")
}

// IntToWords 把非负整数转成英文单词，比如 123 -> "one hundred twenty-three"。
// 负数会返回错误。范围到 999,999,999,999（万亿以内）。
func IntToWords(n int64) (string, error) {
	if n < 0 {
		return "", fmt.Errorf("negative number not supported: %d", n)
	}
	if n == 0 {
		return "zero", nil
	}
	groups := []string{"", "thousand", "million", "billion"}
	var segs []string
	i := 0
	for n > 0 {
		g := n % 1000
		if g > 0 {
			w := under1000(int(g))
			if groups[i] != "" {
				w += " " + groups[i]
			}
			segs = append([]string{w}, segs...)
		}
		n /= 1000
		i++
		if i >= len(groups) {
			break
		}
	}
	return strings.Join(segs, " "), nil
}
