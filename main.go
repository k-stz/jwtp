package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func ReadInput(ioReader io.Reader) (input string, _ error) {
	reader := bufio.NewReader(ioReader)
	input, err := reader.ReadString('\n')
	if err != nil {
		if err != io.EOF {
			return "", err
		}
	}
	return input, nil
}

// if stdin is not being piped or redirectd
func hasStdin() (hasSize bool) {
	stat, err := os.Stdin.Stat()
	if err != nil {
		fmt.Println("os.Stdin.Stat()", err)
		panic(err)
	}

	// '&' is a bitwise, checking if the filemode mask matches with ModeCharDevice ('c')
	// overlaying it with AND will only be non-zero if they allign
	if (stat.Mode() & os.ModeCharDevice) != 0 {
		fmt.Println("Nothing to read from stdin:, not a ModeCharDevice")
		return false
	}
	return true
}

func main() {
	if !hasStdin() {
		fmt.Println("No stdin or pipe, quiting.")
		os.Exit(0)
	}
	input, err := ReadInput(os.Stdin)
	if err != nil {
		fmt.Println("No input given, exiting.")
		return
	}
	// TODO process input here
	fmt.Println("Input is:", input)

}
