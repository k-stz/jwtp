package main

import (
	"fmt"

	"github.com/k-stz/jwtp"
)

func main() {
	cfg := jwtp.Config{
		VerboseLogs: false,
	}
	cliOutput := cfg.Start()
	fmt.Println(cliOutput)
}
