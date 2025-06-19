package main

import (
	"fmt"

	"github.com/k-stz/gotok"
)

func main() {
	cfg := gotok.Config{
		VerboseLogs: false,
	}
	cliOutput := cfg.Start()
	fmt.Println(cliOutput)
}
