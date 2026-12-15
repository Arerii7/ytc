package tui

import (
	"strings"
	"unicode/utf8"
)

// Terminals report the character produced by the active layout, not a scan
// code. Map the standard Russian keyboard to the same US key positions.
var russianKeys = func() map[rune]rune {
	ru := []rune("ёйцукенгшщзхъфывапролджэячсмитьбю.ЁЙЦУКЕНГШЩЗХЪФЫВАПРОЛДЖЭЯЧСМИТЬБЮ,")
	us := []rune("`qwertyuiop[]asdfghjkl;'zxcvbnm,./~QWERTYUIOP{}ASDFGHJKL:\"ZXCVBNM<>?")
	keys := make(map[rune]rune, len(ru))
	for i, r := range ru {
		keys[r] = us[i]
	}
	return keys
}()

func usPosition(r rune) rune {
	if mapped, ok := russianKeys[r]; ok {
		return mapped
	}
	return r
}

// Leave named keys, modifiers, pasted text and multi-rune events alone.
func shortcutKey(key string) string {
	if r, size := utf8.DecodeRuneInString(key); size == len(key) {
		if mapped, ok := russianKeys[r]; ok {
			return string(mapped)
		}
	}
	return key
}

func commandQuery(query string) string {
	return strings.Map(usPosition, query)
}
