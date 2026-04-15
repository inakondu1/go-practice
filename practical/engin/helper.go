package engin

import (
	"strconv"
	"strings"
)

func HesToDec(s string) string {
	test := strings.Fields(s)
	for i := 0; i < len(test); i++ {
		if test[i] == "(hex)" && i > 0 {
			val, err := strconv.ParseInt(test[i-1], 16, 64)
			if err == nil {
				test[i-1] = strconv.FormatInt(val, 10)
			}
			test = append(test[:i], test[i+1:]...)
			i--
		}
	}
	return strings.Join(test, " ")
}

func Bin(s string) string {
	t := strings.Fields(s)
	for i := 0; i < len(t); i++ {
		if t[i] == "(bin)" && i > 0 {
			g, err := strconv.ParseInt(t[i-1], 2, 64)
			if err == nil {
				t[i-1] = strconv.FormatInt(g, 10)
			}
			t = append(t[:i], t[i+1:]...)

			i--
		}
	}
	return strings.Join(t, " ")
}

func Cap(n string) string {
	e := strings.Fields(n)
	for i := 0; i < len(e); i++ {
		if e[i] == "(cap)" && i > 0 {
			e[i-1] = strings.ToUpper(e[i-1][:1]) + strings.ToLower(e[i-1][1:])
			e = append(e[:i], e[i+1:]...)
			i--
		}

	}

	return strings.Join(e, " ")
}

func Lower(t string) string {
	e := strings.Fields(t)
	for i := 0; i < len(e); i++ {
		if e[i] == "(lower)" && i > 0 {
			e[i-1] = strings.ToLower(e[i-1][:1]) + strings.ToUpper(e[i-1][1:])
			e = append(e[:i], e[i+1:]...)
			i--
		}

	}

	return strings.Join(e, " ")
}
func Up(p string) string {

	e := strings.Fields(p)
	for i := 0; i < len(e); i++ {
		if e[i] == "(up)" && i > 0 {
			e[i-1] = strings.ToUpper(e[i-1])
			e = append(e[:i], e[i+1:]...)
			i--
		}

	}

	return strings.Join(e, " ")
}

func FixPunc(word string) string {
	word = strings.ReplaceAll(word, " .", ".")
	word = strings.ReplaceAll(word, " ,", ".,")
	return word

}
func FixQuote(t string) string {
	t = strings.ReplaceAll(t, " .", ".")
	t = strings.ReplaceAll(t, " '", "'")
	return t

}
func FixArticle(sentence string) string {
	words := strings.Fields(sentence)
	for i := 0; i < len(words); i++ {
		if strings.ToLower(words[i]) == "a" {
			first := strings.ToLower(string(words[i+1][0]))
			if strings.ContainsAny(first, "aeiouh") {
				if words[i] == "A" {
					words[i] = "An"
				}
				if words[i] == "a" {
					words[i] = "an"
				}
			}
		}
	}

	return strings.Join(words, " ")
}
