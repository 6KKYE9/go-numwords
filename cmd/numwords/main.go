package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"

	"numwords"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		line := sc.Text()
		line = trimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.ParseInt(line, 10, 64)
		if err != nil {
			fmt.Fprintf(os.Stderr, "skip: %q is not an integer\n", line)
			continue
		}
		w, err := numwords.IntToWords(n)
		if err != nil {
			fmt.Fprintf(os.Stderr, "skip: %v\n", err)
			continue
		}
		fmt.Println(w)
	}
}

func trimSpace(s string) string {
	start, end := 0, len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\r' || s[start] == '\n') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\r' || s[end-1] == '\n') {
		end--
	}
	return s[start:end]
}
