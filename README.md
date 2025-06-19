
# Usage
```shell
Usage: jwtp [ token | -test | - ] [-v]

  jwtp decodes JSON web tokens. Can Read from STDIN or from from token given as first arg.
  - If 'token' is provided, it's used directly.
  - If '-' is given, or input is piped, token is read from stdin.

Options:
  -v       Enable verbose logging
  -test    Use a built-in test token

Example:
  jwtp eyJhbGciOiJSUzI...
  echo <my-jwt-token> | jwtp
```

# Install

``` bash
go install github.com/k-stz/gotok/cmd/jwtp@latest
```

# Inspiration
Provide the following functionality as a go CLI:
```bash
decode_base64_url() {
  local len=$((${#1} % 4))
  local result="$1"
  if [ $len -eq 2 ]; then result="$1"'=='
  elif [ $len -eq 3 ]; then result="$1"'=' 
  fi
  echo "$result" | tr '_-' '/+' | openssl enc -d -base64
}

decode_jwt(){
   decode_base64_url $(echo -n $2 | cut -d "." -f $1) | jq .
}

# Decode JWT header
alias jwth="decode_jwt 1"

# Decode JWT Payload
alias jwtp="decode_jwt 2"
```
source: Thomas Darimont, https://gist.github.com/thomasdarimont/46358bc8167fce059d83a1ebdb92b0e7

# JWT
Read more about them here: https://jwt.io/introduction
