package main

import (
	"fmt"
	"strings"
)

type HTTPRequest struct {
	Method      string
	Target      string
	Path        string
	QueryParams map[string]string
	Version     string
	Headers     map[string]string
	Body        []byte
}

// Stringer interface faithfully serializes the HTTPRequest structure
func (request HTTPRequest) String() string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "%s %s %s\r\n", request.Method, request.Target, request.Version)

	for key, value := range request.Headers {
		fmt.Fprintf(&builder, "%s: %s\r\n", key, value)
	}

	// Blank line before the body
	builder.WriteString("\r\n")

	if len(request.Body) > 0 {
		builder.Write(request.Body)
	}

	return builder.String()
}