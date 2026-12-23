package main

import (
	"fmt"
	"os"

	letras "github.com/nbkdevs/letras-diferentes-go"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Uso: letras-diferentes <texto> [estilo]")
		os.Exit(1)
	}
	style := "negrito"
	if len(os.Args) >= 3 {
		style = os.Args[2]
	}
	out, err := letras.Stylize(os.Args[1], style)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(out)
}
