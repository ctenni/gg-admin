package stringsTool

import "unicode/utf8"

// countCharacters 计算字符串中的字符个数，将汉字也视为一个字符。
func CountCharacters(s string) int {
	count := utf8.RuneCountInString(s)
	return count
}
