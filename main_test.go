package main

import (
	"os"
	"strings"
	"testing"
)

// testin
func TestTokenViaArgs(t *testing.T) {
	// setup cli
	os.Args[1] = testK8sToken

	cfg := Config{
		VerboseLogs: true,
	}
	cliOutput := cfg.Start()

	expected := "140ac236-f905-46d0-8524-ce2100e3c844k"
	if !strings.Contains(cliOutput, expected) {
		t.Error("Expected output to contain", expected, "got cliOutput", cliOutput)
	}

}

// func TestMain(t *testing.T) {
// 	tc := []struct {
// 		input      string
// 		want       string
// 		errMessage string
// 	}{{
// 		input:      "my test input",
// 		want:       "my test input",
// 		errMessage: "",
// 	}, {
// 		input:      "",
// 		want:       "",
// 		errMessage: "",
// 	}}

// 	for _, tt := range tc {
// 		stringReader := strings.NewReader(tt.input)
// 		got, err := ReadInput(stringReader)
// 		if got != tt.want {
// 			t.Error("got", got, "want", tt.want)
// 		}
// 		var errMsg string
// 		if err != nil {
// 			errMsg = err.Error()
// 		}
// 		if errMsg != tt.errMessage {
// 			t.Error("got errMsg", errMsg, "want errMsg", tt.errMessage)
// 		}
// 	}
// }

// TOKEN TESTING
//const testtoken string = "eyJhbGciOiJSUzI1NiIsImtpZCI6ImxJSTRtd3oyQlBQeEM3RXE5cF82T3B2VEgyRTQ5a09aQXpPNjVNNnZGLWMifQ.eyJhdWQiOlsiaHR0cHM6Ly9rdWJlcm5ldGVzLmRlZmF1bHQuc3ZjLmNsdXN0ZXIubG9jYWwiLCJrM3MiXSwiZXhwIjoxNzgxNTQ2NzY0LCJpYXQiOjE3NTAwMTA3NjQsImlzcyI6Imh0dHBzOi8va3ViZXJuZXRlcy5kZWZhdWx0LnN2Yy5jbHVzdGVyLmxvY2FsIiwianRpIjoiODM4ZTAzM2ItMzVmZi00OGI0LWFhZGItMjgwOTkzMTg5OTVlIiwia3ViZXJuZXRlcy5pbyI6eyJuYW1lc3BhY2UiOiJkZWZhdWx0Iiwibm9kZSI6eyJuYW1lIjoiazNkLW15Y2x1c3Rlci1zZXJ2ZXItMCIsInVpZCI6ImU0ZDMzODdlLTZmN2ItNGIxMC05MGE0LWFhN2YxNDA1ZDE3NCJ9LCJwb2QiOnsibmFtZSI6Im15LWN1cmwtZGVwbG95LTZmNGQ3ODljYmItNmM4OWYiLCJ1aWQiOiIxNDBhYzIzNi1mOTA1LTQ2ZDAtODUyNC1jZTIxMDBlM2M4NDQifSwic2VydmljZWFjY291bnQiOnsibmFtZSI6ImN1cmwtc2EiLCJ1aWQiOiIyMDI1ZDk5ZS00YTdkLTQwNDgtODlhNS0yNGU0NzNmY2IxYmQifSwid2FybmFmdGVyIjoxNzUwMDE0MzcxfSwibmJmIjoxNzUwMDEwNzY0LCJzdWIiOiJzeXN0ZW06c2VydmljZWFjY291bnQ6ZGVmYXVsdDpjdXJsLXNhIn0.kmceOSeSY0Nnlr7TbxHqm37NGq00pu_eXox87IiCPmMJeXYujcrpMZ7Z6fr6Od4hVSYECavf-6ZvUWLDetjfzdiheyDNCtz_a7WItvhorhsQQmoPOO9jAS993s7wx7NjFsXHn67mnTBoHLpcY_YsdhGUXdl6XOXSaK1kd-31nD6mLfcBQVPmIyT065cDcKqCDpeMRhAZT545jH-fUNAlosDYfUSX4LPgnWgAjrmjzMaIafpyERTdtOF0J7lUkdRy3pKPUfoV9xOViHN3QyRvBJT8Nyrb6XPFSuXsEVgLVPR1PTIgJFb_FfnYsMNYcdYssrozTVRZZfk2msZwN8YaUQ"

// the tree segments:
// "eyJhbGciOiJSUzI1NiIsImtpZCI6ImxJSTRtd3oyQlBQeEM3RXE5cF82T3B2VEgyRTQ5a09aQXpPNjVNNnZGLWMifQ"
// "eyJhdWQiOlsiaHR0cHM6Ly9rdWJlcm5ldGVzLmRlZmF1bHQuc3ZjLmNsdXN0ZXIubG9jYWwiLCJrM3MiXSwiZXhwIjoxNzgxNTQ2NzY0LCJpYXQiOjE3NTAwMTA3NjQsImlzcyI6Imh0dHBzOi8va3ViZXJuZXRlcy5kZWZhdWx0LnN2Yy5jbHVzdGVyLmxvY2FsIiwianRpIjoiODM4ZTAzM2ItMzVmZi00OGI0LWFhZGItMjgwOTkzMTg5OTVlIiwia3ViZXJuZXRlcy5pbyI6eyJuYW1lc3BhY2UiOiJkZWZhdWx0Iiwibm9kZSI6eyJuYW1lIjoiazNkLW15Y2x1c3Rlci1zZXJ2ZXItMCIsInVpZCI6ImU0ZDMzODdlLTZmN2ItNGIxMC05MGE0LWFhN2YxNDA1ZDE3NCJ9LCJwb2QiOnsibmFtZSI6Im15LWN1cmwtZGVwbG95LTZmNGQ3ODljYmItNmM4OWYiLCJ1aWQiOiIxNDBhYzIzNi1mOTA1LTQ2ZDAtODUyNC1jZTIxMDBlM2M4NDQifSwic2VydmljZWFjY291bnQiOnsibmFtZSI6ImN1cmwtc2EiLCJ1aWQiOiIyMDI1ZDk5ZS00YTdkLTQwNDgtODlhNS0yNGU0NzNmY2IxYmQifSwid2FybmFmdGVyIjoxNzUwMDE0MzcxfSwibmJmIjoxNzUwMDEwNzY0LCJzdWIiOiJzeXN0ZW06c2VydmljZWFjY291bnQ6ZGVmYXVsdDpjdXJsLXNhIn0"
// "kmceOSeSY0Nnlr7TbxHqm37NGq00pu_eXox87IiCPmMJeXYujcrpMZ7Z6fr6Od4hVSYECavf-6ZvUWLDetjfzdiheyDNCtz_a7WItvhorhsQQmoPOO9jAS993s7wx7NjFsXHn67mnTBoHLpcY_YsdhGUXdl6XOXSaK1kd-31nD6mLfcBQVPmIyT065cDcKqCDpeMRhAZT545jH-fUNAlosDYfUSX4LPgnWgAjrmjzMaIafpyERTdtOF0J7lUkdRy3pKPUfoV9xOViHN3QyRvBJT8Nyrb6XPFSuXsEVgLVPR1PTIgJFb_FfnYsMNYcdYssrozTVRZZfk2msZwN8YaUQ"
