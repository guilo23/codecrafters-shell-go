package main

import (
	"fmt"
	"strings"
)

func ParseInput(input string) ([]string, error) {
	input = strings.TrimSuffix(input, "\n")
	var commands []string
	var actualArgs strings.Builder
	var quoteChar rune
	escaped := false
	runes := []rune(input)
	for command := range runes {
		char := runes[command]
		if escaped {
			actualArgs.WriteRune(runes[command])
			escaped = false
			continue
		}
		if char == '\\' && quoteChar != '\'' {
			escaped = true
			continue
		}
		if char == '\'' || char == '"' {
			if quoteChar == 0 {
				quoteChar = char
				continue
			} else if quoteChar == char {

				quoteChar = 0
				continue
			}
		}
		if char == ' ' && quoteChar == 0 {
			if actualArgs.Len() > 0 {
				commands = append(commands, actualArgs.String())
				actualArgs.Reset()
			}
			continue
		}
		actualArgs.WriteRune(runes[command])
	}
	if escaped {
		actualArgs.WriteRune('\\')
	}
	if actualArgs.Len() > 0 {
		commands = append(commands, actualArgs.String())
	}
	if quoteChar != 0 {
		return nil, fmt.Errorf("Syntax error: unmatched %c", quoteChar)
	}
	return commands, nil
}
func checkRedirect(commands []string) ([]string,string,bool){
	for i,cmd := range commands {
		if cmd == ">" || cmd == "1"{
			if i+1 < len(commands){
				arquivo := commands[i+1]
				limpo:= append([]string{},commands[:i]...)
				limpo = append(limpo,commands[i+2:]...)
				return limpo,arquivo,true
			}
		}
		if cmd == "1>" {
			if i+1 < len(commands){
				arquivo := commands[i+1]
				limpo := append([]string{},commands[:i]...)
				limpo = append(limpo,commands[i+2:]...)
				return limpo,arquivo,true
			}
		}
	}
	return commands,"",false
}
