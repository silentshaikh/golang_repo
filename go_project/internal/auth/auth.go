package auth

import (
	"errors"
	"net/http"
	"strings"
)

func GetAPIKey(headers http.Header) (string, error) {
	theValue := headers.Get("Authorization")
	if theValue == "" {
		return "", errors.New("no authentication info found")
	}
	theValues := strings.Split(theValue, " ")
	if len(theValues) != 2 {
		return "",errors.New("malformed auth header")
	}
	if theValues[0] != "ApiKey"{
		return "", errors.New("malformed first part of auth header")
	}
	return theValues[1],nil
}

