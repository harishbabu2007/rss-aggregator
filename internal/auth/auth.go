package auth

import (
	"errors"
	"net/http"
	"strings"
)

// errors aliases
var (
	noAuthError = errors.New("no authorization found")
	malformedAuthHeaderError = errors.New("malformed auth header")
)




// GetApiKey extracts an API key from
// the headers of a HTTP request
// Example:
// 		Authorization: ApiKey {key}
func GetAPIKey(headers http.Header) (string, error) {
	authorization := headers.Get("Authorization")
	if (authorization == "") {
		return "", noAuthError
	}

	vals := strings.Split(authorization, " ")
	if (len(vals) != 2) {
		return "", malformedAuthHeaderError
	}

	if (vals[0] != "ApiKey") {
		return "", malformedAuthHeaderError
	}

	return vals[1], nil
}