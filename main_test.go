package main

import (
	"strings"
	"testing"
)

func TestMain(t *testing.T) {
	tc := []struct {
		input      string
		want       string
		errMessage string
	}{{
		input:      "my test input",
		want:       "my test input",
		errMessage: "",
	}, {
		input:      "",
		want:       "",
		errMessage: "",
	}}

	for _, tt := range tc {
		stringReader := strings.NewReader(tt.input)
		got, err := ReadInput(stringReader)
		if got != tt.want {
			t.Error("got", got, "want", tt.want)
		}
		var errMsg string
		if err != nil {
			errMsg = err.Error()
		}
		if errMsg != tt.errMessage {
			t.Error("got errMsg", errMsg, "want errMsg", tt.errMessage)
		}
	}
}
