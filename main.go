package main

import (
	"fmt"
	"os"
)

type tokenKind int

const (
	TK_ILLEGAL tokenKind = iota
	TK_NUM
	TK_LBRACE
)

type token struct {
	kind  tokenKind
	start int
	end   int
}

func isDigit(c byte) bool {
	return '0' <= c && c <= '9'
}

func readNumber(s string, pos int) (int, error) {
	if pos < len(s) && s[pos] == '-' {
		pos++
	}

	if pos >= len(s) || !isDigit(s[pos]) {
		return 0, fmt.Errorf("expected digit at position %d", pos)
	}

	if s[pos] == '0' {
		pos++
		if pos < len(s) && isDigit(s[pos]) {
			return 0, fmt.Errorf("leading zero at position %d", pos-1)
		}
	} else {
		for pos < len(s) && isDigit(s[pos]) {
			pos++
		}
	}

	return pos, nil
}

func tokenize(s string) ([]token, error) {
	var tokens []token
	var pos int

	for pos < len(s) {
		c := s[pos]
		switch {
		case c == ' ':
			pos++
		case c == '{':
			tok := token{TK_LBRACE, pos, pos + 1}
			tokens = append(tokens, tok)
			pos++
		case c == '-' || isDigit(c):
			end, err := readNumber(s, pos)
			if err != nil {
				return nil, err
			}
			tokens = append(tokens, token{TK_NUM, pos, end})
			pos = end

		default:
			return nil, fmt.Errorf("unexpected character %q at position %d", c, pos)

		}
	}
	return tokens, nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: gojp <json>")
		os.Exit(1)
	}

	input := os.Args[1]
	_, err := tokenize(input)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("OK")
}
