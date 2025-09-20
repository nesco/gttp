package main

import (
	"fmt"
	"strings"
)

type HTTPResponse struct {
	Version    string
	StatusCode string
	StatusText string
	Headers    map[string]string
	Body       []byte
}

func (response HTTPResponse) String() string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "%s %s %s\r\n", response.Version, response.StatusCode, response.StatusText)

	for key, value := range response.Headers {
		fmt.Fprintf(&builder, "%s: %s\r\n", key, value)
	}

	// Blank line before the body
	builder.WriteString("\r\n")

	if len(response.Body) > 0 {
		builder.Write(response.Body)
	}

	return builder.String()
}