package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func ReadInput(io.Reader) (input string, _ error) {
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		if err != io.EOF {
			return "", err
		}
	}
	fmt.Println("Input is:", input)
	return input, nil
}

func main() {
	input, err := ReadInput(os.Stdin)
	if err != nil {
		fmt.Println("No input given, exiting.")
		return
	}
	// TODO process input here
	fmt.Println("Input is:", input)

}
