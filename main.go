package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

func ReadInput(ioReader io.Reader) string {
	bytes, err := io.ReadAll(ioReader)
	if err != nil {
		panic(err)
	}
	return string(bytes)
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
		fmt.Println("hasStdin() Nothing to read from stdin: no ModeCharDevice in: pipe something into the program")
		return false
	}
	return true
}

func translateChars(input, replaceChars, withChars string) (output string) {
	var buf bytes.Buffer
	replaceRunes := []rune(replaceChars)
	withRunes := []rune(withChars)
	for _, inputRune := range input {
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

// Basically: echo <my-input> | base64 -d
func base64Decode(input string) string {
	data, err := base64.StdEncoding.DecodeString(input)
	if err != nil {
		fmt.Println("data faield:", data)

		log.Fatal("error:", err)
	}
	return string(data)
}

func newBD(input string) {
	reader := strings.NewReader(input)
	decoder := base64.NewDecoder(base64.StdEncoding, reader)
	fmt.Println("decoded string directly to stdout:")
	_, err := io.Copy(os.Stdout, decoder)
	if err != nil {
		fmt.Println("parsing didn't quite work yet:", err)
	}
}

func libBD(input string) {
	var jwt jwt.Token
	fmt.Println("jwt", jwt)
}

// from a k3d-pod in local cluster
const testK8sToken string = "eyJhbGciOiJSUzI1NiIsImtpZCI6ImxJSTRtd3oyQlBQeEM3RXE5cF82T3B2VEgyRTQ5a09aQXpPNjVNNnZGLWMifQ.eyJhdWQiOlsiaHR0cHM6Ly9rdWJlcm5ldGVzLmRlZmF1bHQuc3ZjLmNsdXN0ZXIubG9jYWwiLCJrM3MiXSwiZXhwIjoxNzgxNTQ2NzY0LCJpYXQiOjE3NTAwMTA3NjQsImlzcyI6Imh0dHBzOi8va3ViZXJuZXRlcy5kZWZhdWx0LnN2Yy5jbHVzdGVyLmxvY2FsIiwianRpIjoiODM4ZTAzM2ItMzVmZi00OGI0LWFhZGItMjgwOTkzMTg5OTVlIiwia3ViZXJuZXRlcy5pbyI6eyJuYW1lc3BhY2UiOiJkZWZhdWx0Iiwibm9kZSI6eyJuYW1lIjoiazNkLW15Y2x1c3Rlci1zZXJ2ZXItMCIsInVpZCI6ImU0ZDMzODdlLTZmN2ItNGIxMC05MGE0LWFhN2YxNDA1ZDE3NCJ9LCJwb2QiOnsibmFtZSI6Im15LWN1cmwtZGVwbG95LTZmNGQ3ODljYmItNmM4OWYiLCJ1aWQiOiIxNDBhYzIzNi1mOTA1LTQ2ZDAtODUyNC1jZTIxMDBlM2M4NDQifSwic2VydmljZWFjY291bnQiOnsibmFtZSI6ImN1cmwtc2EiLCJ1aWQiOiIyMDI1ZDk5ZS00YTdkLTQwNDgtODlhNS0yNGU0NzNmY2IxYmQifSwid2FybmFmdGVyIjoxNzUwMDE0MzcxfSwibmJmIjoxNzUwMDEwNzY0LCJzdWIiOiJzeXN0ZW06c2VydmljZWFjY291bnQ6ZGVmYXVsdDpjdXJsLXNhIn0.kmceOSeSY0Nnlr7TbxHqm37NGq00pu_eXox87IiCPmMJeXYujcrpMZ7Z6fr6Od4hVSYECavf-6ZvUWLDetjfzdiheyDNCtz_a7WItvhorhsQQmoPOO9jAS993s7wx7NjFsXHn67mnTBoHLpcY_YsdhGUXdl6XOXSaK1kd-31nD6mLfcBQVPmIyT065cDcKqCDpeMRhAZT545jH-fUNAlosDYfUSX4LPgnWgAjrmjzMaIafpyERTdtOF0J7lUkdRy3pKPUfoV9xOViHN3QyRvBJT8Nyrb6XPFSuXsEVgLVPR1PTIgJFb_FfnYsMNYcdYssrozTVRZZfk2msZwN8YaUQ"

// Checks whether os.Args contains
func argsContains(option string) bool {
	for _, v := range os.Args {
		if v == option {
			return true
		}
	}
	return false
}

// Tries to read Token from stdin. If none given, tries to read from cli
func getToken() (token string) {
	var inputReader io.Reader = os.Stdin
	if hasStdin() {
		return ReadInput(inputReader)
	}
	if len(os.Args) > 1 {
		if os.Args[1] == "-test" {
			fmt.Println("Using test Kubernetes token:", testK8sToken)
			return testK8sToken
		}
		token := os.Args[1]
		return token
	}
	fmt.Println("Usage: jwtp [ token | -test ]")
	os.Exit(1)
	return
}

// from jwt docs libarry example
var tokenString string = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJmb28iOiJiYXIiLCJpc3MiOiJ0ZXN0IiwiYXVkIjoic2luZ2xlIn0.QAWg1vGvnqRuCFTMcPkjZljXHh8U3L_qUjszOtQbeaA"

func main() {
	rawToken := getToken()

	token, _, err := jwt.NewParser().ParseUnverified(rawToken, jwt.MapClaims{})
	if err != nil {
		log.Fatalf("Error parsing token: %v", err)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok {

		if argsContains("-nojson") {
			for k, v := range claims {
				fmt.Printf("%s: %v\n", k, v)
			}
		} else {
			jsonBytes, err := json.MarshalIndent(claims, "", "  ")
			if err != nil {
				log.Fatalf("Error marshalling claims to JSON: %v", err)
			}
			fmt.Println(string(jsonBytes))
		}

	} else {
		log.Println("Unable to parse claims as MapClaims")
	}
}

// trSegments 0: eyJhbGciOiJSUzI1NiIsImtpZCI6ImxJSTRtd3oyQlBQeEM3RXE5cF82T3B2VEgyRTQ5a09aQXpPNjVNNnZGLWMifQ
// trSegments 1: eyJhdWQiOlsiaHR0cHM6Ly9rdWJlcm5ldGVzLmRlZmF1bHQuc3ZjLmNsdXN0ZXIubG9jYWwiLCJrM3MiXSwiZXhwIjoxNzgxNTQ2NzY0LCJpYXQiOjE3NTAwMTA3NjQsImlzcyI6Imh0dHBzOi8va3ViZXJuZXRlcy5kZWZhdWx0LnN2Yy5jbHVzdGVyLmxvY2FsIiwianRpIjoiODM4ZTAzM2ItMzVmZi00OGI0LWFhZGItMjgwOTkzMTg5OTVlIiwia3ViZXJuZXRlcy5pbyI6eyJuYW1lc3BhY2UiOiJkZWZhdWx0Iiwibm9kZSI6eyJuYW1lIjoiazNkLW15Y2x1c3Rlci1zZXJ2ZXItMCIsInVpZCI6ImU0ZDMzODdlLTZmN2ItNGIxMC05MGE0LWFhN2YxNDA1ZDE3NCJ9LCJwb2QiOnsibmFtZSI6Im15LWN1cmwtZGVwbG95LTZmNGQ3ODljYmItNmM4OWYiLCJ1aWQiOiIxNDBhYzIzNi1mOTA1LTQ2ZDAtODUyNC1jZTIxMDBlM2M4NDQifSwic2VydmljZWFjY291bnQiOnsibmFtZSI6ImN1cmwtc2EiLCJ1aWQiOiIyMDI1ZDk5ZS00YTdkLTQwNDgtODlhNS0yNGU0NzNmY2IxYmQifSwid2FybmFmdGVyIjoxNzUwMDE0MzcxfSwibmJmIjoxNzUwMDEwNzY0LCJzdWIiOiJzeXN0ZW06c2VydmljZWFjY291bnQ6ZGVmYXVsdDpjdXJsLXNhIn0
// trSegments 2: kmceOSeSY0Nnlr7TbxHqm37NGq00pu/eXox87IiCPmMJeXYujcrpMZ7Z6fr6Od4hVSYECavf+6ZvUWLDetjfzdiheyDNCtz/a7WItvhorhsQQmoPOO9jAS993s7wx7NjFsXHn67mnTBoHLpcY/YsdhGUXdl6XOXSaK1kd+31nD6mLfcBQVPmIyT065cDcKqCDpeMRhAZT545jH+fUNAlosDYfUSX4LPgnWgAjrmjzMaIafpyERTdtOF0J7lUkdRy3pKPUfoV9xOViHN3QyRvBJT8Nyrb6XPFSuXsEVgLVPR1PTIgJFb/FfnYsMNYcdYssrozTVRZZfk2msZwN8YaUQ
