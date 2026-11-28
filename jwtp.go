package gotok

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"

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
		slog.Debug(("Nothing on stdin: no ModeCharDevice in: pipe something into the program"))
		return false
	}
	return true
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

// Prints the help page and exits
func printUsage() {
	fmt.Print(`Usage: jwtp [ token | -test | - ] [-v] [--help]

  jwtp decodes JSON Web Tokens. It can read the token from STDIN or from the first argument.
  - If 'token' is provided, it's used directly.
  - If '-' is given, or input is piped, the token is read from STDIN.

Options:
  -v       Enable verbose logging
  -test    Use a built-in test token
  --help   Print this help page

Examples:
  jwtp eyJhbGciOiJSUzI...
  echo <my-jwt-token> | jwtp
`)
	os.Exit(0)
}

// Tries to read Token from stdin. If none given, tries to read from cli
func getToken() (token string) {
	// --help takes precedence over everything, even piped input
	if argsContains("--help") {
		printUsage()
	}
	var inputReader io.Reader = os.Stdin
	if hasStdin() {
		return ReadInput(inputReader)
	}
	if len(os.Args) > 1 {
		if os.Args[1] == "-test" {
			slog.Info("Using test Kubernetes token:", "token", testK8sToken)

			return testK8sToken
		}
		token := os.Args[1]
		return token
	}

	printUsage()
	return
}

// from jwt docs libarry example
const tokenString string = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJmb28iOiJiYXIiLCJpc3MiOiJ0ZXN0IiwiYXVkIjoic2luZ2xlIn0.QAWg1vGvnqRuCFTMcPkjZljXHh8U3L_qUjszOtQbeaA"

// Parses rawToken to string of either json or simple output when os.Args has "-nojson"
func parseToken(rawToken string) (string, error) {
	token, _, err := jwt.NewParser().ParseUnverified(rawToken, jwt.MapClaims{})
	if err != nil {
		slog.Error("parseToken", "err", err)
		return "", err
	}
	var output string
	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		if argsContains("-nojson") {
			for k, v := range claims {
				output = output + fmt.Sprintf("%s: %v\n", k, v)
			}
		} else {
			jsonBytes, err := json.MarshalIndent(claims, "", "  ")
			if err != nil {
				return "", fmt.Errorf("Error marshalling claims to JSON: %w", err)
			}
			output = string(jsonBytes)
		}
	} else {
		return "", errors.New("Unable to parse claims as MapClaims")

	}
	return output, nil

}

func testLogging() {
	slog.Debug("Debug log test", "user", os.Getenv("USER"))
	slog.Info("Info log test", "key", "value")
	slog.Error("Error log test",
		"home", slog.StringValue(os.Getenv("HOME")))
}

type Config struct {
	VerboseLogs bool // whether to print debug logs
	TestToken   bool
}

// Returns closer for logfile output. Is nil when redirected to stdout, so test before calling Close() on it
func (cfg Config) setupLogging() io.Closer {
	programLevel := new(slog.LevelVar) // Info by default
	if cfg.VerboseLogs {
		programLevel.Set(slog.LevelDebug)
	}

	var logOutput io.Writer
	var closer io.Closer
	filename, ok := os.LookupEnv("LOG_FILE")
	if ok {
		file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			panic(err)
		}
		logOutput = file
		closer = file
	} else {
		logOutput = os.Stdout
	}
	h := slog.NewTextHandler(logOutput, &slog.HandlerOptions{Level: programLevel})
	logger := slog.New(h)

	slog.SetDefault(logger)

	//testLogging()
	return closer
}

func (cfg Config) parseCLIOptions() {

}

func (cfg Config) Start() (token string) {
	closer := cfg.setupLogging()
	if closer != nil {
		defer closer.Close()
	}

	rawToken := getToken()
	parsedToken, err := parseToken(rawToken)
	if err != nil {
		slog.Error("parsedToken result", "err", err)
		os.Exit(1)
	}

	return parsedToken
}

// trSegments 0: eyJhbGciOiJSUzI1NiIsImtpZCI6ImxJSTRtd3oyQlBQeEM3RXE5cF82T3B2VEgyRTQ5a09aQXpPNjVNNnZGLWMifQ
// trSegments 1: eyJhdWQiOlsiaHR0cHM6Ly9rdWJlcm5ldGVzLmRlZmF1bHQuc3ZjLmNsdXN0ZXIubG9jYWwiLCJrM3MiXSwiZXhwIjoxNzgxNTQ2NzY0LCJpYXQiOjE3NTAwMTA3NjQsImlzcyI6Imh0dHBzOi8va3ViZXJuZXRlcy5kZWZhdWx0LnN2Yy5jbHVzdGVyLmxvY2FsIiwianRpIjoiODM4ZTAzM2ItMzVmZi00OGI0LWFhZGItMjgwOTkzMTg5OTVlIiwia3ViZXJuZXRlcy5pbyI6eyJuYW1lc3BhY2UiOiJkZWZhdWx0Iiwibm9kZSI6eyJuYW1lIjoiazNkLW15Y2x1c3Rlci1zZXJ2ZXItMCIsInVpZCI6ImU0ZDMzODdlLTZmN2ItNGIxMC05MGE0LWFhN2YxNDA1ZDE3NCJ9LCJwb2QiOnsibmFtZSI6Im15LWN1cmwtZGVwbG95LTZmNGQ3ODljYmItNmM4OWYiLCJ1aWQiOiIxNDBhYzIzNi1mOTA1LTQ2ZDAtODUyNC1jZTIxMDBlM2M4NDQifSwic2VydmljZWFjY291bnQiOnsibmFtZSI6ImN1cmwtc2EiLCJ1aWQiOiIyMDI1ZDk5ZS00YTdkLTQwNDgtODlhNS0yNGU0NzNmY2IxYmQifSwid2FybmFmdGVyIjoxNzUwMDE0MzcxfSwibmJmIjoxNzUwMDEwNzY0LCJzdWIiOiJzeXN0ZW06c2VydmljZWFjY291bnQ6ZGVmYXVsdDpjdXJsLXNhIn0
// trSegments 2: kmceOSeSY0Nnlr7TbxHqm37NGq00pu/eXox87IiCPmMJeXYujcrpMZ7Z6fr6Od4hVSYECavf+6ZvUWLDetjfzdiheyDNCtz/a7WItvhorhsQQmoPOO9jAS993s7wx7NjFsXHn67mnTBoHLpcY/YsdhGUXdl6XOXSaK1kd+31nD6mLfcBQVPmIyT065cDcKqCDpeMRhAZT545jH+fUNAlosDYfUSX4LPgnWgAjrmjzMaIafpyERTdtOF0J7lUkdRy3pKPUfoV9xOViHN3QyRvBJT8Nyrb6XPFSuXsEVgLVPR1PTIgJFb/FfnYsMNYcdYssrozTVRZZfk2msZwN8YaUQ
