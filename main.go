package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		_, err := fmt.Print("Pokedex > ")
		if err != nil {
			fmt.Fprintln(os.Stderr, "reading standard input:", err)
		}
		if scanner.Scan() {
			line := scanner.Text()
			words := cleanInput(line)
			fmt.Printf("Your command was: %v\n", words[0])
		}
		if err := scanner.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "processing standard input:", err)
		}
	}
}
