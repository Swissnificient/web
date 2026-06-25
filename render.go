package main

import (
	"strings"
)

func Render(text string, banner map[rune][]string)string {
	var result strings.Builder

	input := strings.Split(text, "\n")

	for _, word := range input {
		for row := range 8 {
			var line strings.Builder
			for _, cha := range word {
				font := banner[cha][row]
				line.WriteString(font)
			}
			result.WriteString(line.String()) ; result.WriteString("\n")
		}
	}
	return result.String()
}