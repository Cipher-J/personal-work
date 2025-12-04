package piscine

import "github.com/01-edu/z01"

func PrintStr(s string) {
	for _, i := range s {
		if i == '\n' {
			z01.PrintRune('\\')
			z01.PrintRune('n')
		} else {
			z01.PrintRune(i)
		}
	}
}
