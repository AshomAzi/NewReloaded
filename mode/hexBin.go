package mode

import (
	"log"
	"strconv"
	"strings"
)

func check(e error) {
	if e != nil {
		log.Fatal(e)
	}
}

func HexToBin(s string) string {

	new := strings.Fields(s)
	for i, v := range new {
		if v == "(hex)" && i > 0 {
			before, err := strconv.ParseInt(new[i-1], 16, 64)
			check(err)
			new[i-1] = strconv.FormatInt(before, 10)
			new = append(new[:i], new[i+1:]... )
		} else if v == "(bin)" && i > 0 {
			before, err := strconv.ParseInt(new[i-1], 2, 64)
			check(err)
			new[i-1] = strconv.FormatInt(before, 10)
			new = append(new[:i], new[i+1:]...)
		}
	}
	return strings.Join(new, " ")
}


func AtoAn(s string) string {
	vowel := "aeiouAEIOU"
	new := strings.Fields(s)
	for i, v := range new {
		if v == "a" && i < len(new) && strings.Contains(vowel, new[i+1][:1]) {
			new[i] = "an"
		}
	}
	return strings.Join(new, " ")
}
