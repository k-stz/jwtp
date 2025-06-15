package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestMain(t *testing.T) {
	testInput := "my test input"
	stringReader := strings.NewReader(testInput)
	input, err := ReadInput(stringReader)
	if err != nil {
		t.Error("for testinput", testInput, "got error", err)
	}
	fmt.Println("all well, input is:", input)
}
