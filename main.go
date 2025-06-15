package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

func ReadInput(ioReader io.Reader) (string, error) {
	bytes, err := io.ReadAll(ioReader)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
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
		fmt.Println("λ Nothing to read from stdin: no ModeCharDevice in: pipe something into the program")
		return false
	}
	return true
}

func translateChars(input, replaceChars, withChars string) (output string) {
	var buf bytes.Buffer
	replaceRunes := []rune(replaceChars)
	withRunes := []rune(withChars)
	fmt.Println("WithRuntes:", withRunes)
	for i, inputRune := range input {
		fmt.Println("range over:", inputRune, "index:", i)
		var someMatched bool = false
		for i, replaceRune := range replaceRunes {
			if inputRune == replaceRune {
				buf.WriteRune(withRunes[i])
				someMatched = true
				break
			}
		}
		if !someMatched {
			// because non matched, write out rune unchanged
			buf.WriteRune(inputRune)
		}
	}
	return buf.String()
}

func main() {
	if !hasStdin() {
		os.Exit(0)
	}
	input, err := ReadInput(os.Stdin)
	if err != nil {
		fmt.Println("λ No input given, exiting.")
		return
	}
	segments := strings.Split(input, ".")
	fmt.Println("segments 0:", segments[0])
	fmt.Println("segments 1:", segments[1])
	fmt.Println("segments 2:", segments[2])

	var trSegments []string
	for _, segment := range segments {
		trSegments = append(trSegments, translateChars(segment, "_-", "/+"))
	}

	fmt.Println("trSegments 0:", trSegments[0])
	fmt.Println("trSegments 1:", trSegments[1])
	fmt.Println("trSegments 2:", trSegments[2])

	// fmt.Println("segments 1:", segments[1])
	// fmt.Println("segments 2:", segments[2])

}
