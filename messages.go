package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type ProblemBody struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail"`
	Instance string `json:"instance,omitempty"`
}

// getCommonHeaders returns standard headers that should be included in all responses
func getCommonHeaders() map[string]string {
	return map[string]string{
		"Date":       time.Now().UTC().Format(time.RFC1123),
		"Connection": "close",
		"Server":     "GTTP/1.0",
	}
}

func createBadRequest(title string, detail string) (HTTPResponse, error) {

	ProblemBody := ProblemBody{
		Type:   "about:blank",
		Title:  title,
		Status: 400,
		Detail: detail,
	}

	body, err := json.Marshal(ProblemBody)

	if err != nil {
		return HTTPResponse{}, fmt.Errorf("unable to marshal problem body: %w", err)
	}

	contentLength := len(body)

	headers := getCommonHeaders()
	headers["Content-Type"] = "application/problem+json"
	headers["Content-Length"] = strconv.Itoa(contentLength)

	response := HTTPResponse{
		Version:    "HTTP/1.1",
		StatusCode: "400",
		StatusText: "Bad Request",
		Headers:    headers,
		Body:       body,
	}

	return response, nil
}

func create501NotImplemented(method string) (HTTPResponse, error) {
	problemBody := ProblemBody{
		Type:   "about:blank",
		Title:  "Not Implemented",
		Status: 501,
		Detail: fmt.Sprintf("The server does not support the %s method", method),
	}

	body, err := json.Marshal(problemBody)

	if err != nil {
		return HTTPResponse{}, fmt.Errorf("unable to marshal problem body: %w", err)
	}

	response := HTTPResponse{
		Version:    "HTTP/1.1",
		StatusCode: "501",
		StatusText: "Not Implemented",
		Headers: map[string]string{
			"Connection":     "close",
			"Content-Type":   "application/problem+json",
			"Content-Length": strconv.Itoa(len(body)),
		},
		Body: body,
	}

	return response, nil
}

func create404NotFound(path string) (HTTPResponse, error) {
	problemBody := ProblemBody{
		Type:     "about:blank",
		Title:    "Not Found",
		Status:   404,
		Detail:   fmt.Sprintf("The requested resource '%s' was not found", path),
		Instance: path,
	}

	body, err := json.Marshal(problemBody)

	if err != nil {
		return HTTPResponse{}, fmt.Errorf("unable to marshal problem body: %w", err)
	}

	response := HTTPResponse{
		Version:    "HTTP/1.1",
		StatusCode: "404",
		StatusText: "Not Found",
		Headers: map[string]string{
			"Connection":     "close",
			"Content-Type":   "application/problem+json",
			"Content-Length": strconv.Itoa(len(body)),
		},
		Body: body,
	}

	return response, nil
}

func create405MethodNotAllowed(method string, allowedMethods []string) (HTTPResponse, error) {
	allowed := strings.Join(allowedMethods, ", ")
	problemBody := ProblemBody{
		Type:   "about:blank",
		Title:  "Method Not Allowed",
		Status: 405,
		Detail: fmt.Sprintf("Method %s not allowed. Allowed methods: %s", method, allowed),
	}

	body, err := json.Marshal(problemBody)

	if err != nil {
		return HTTPResponse{}, fmt.Errorf("unable to marshal problem body: %w", err)
	}

	response := HTTPResponse{
		Version:    "HTTP/1.1",
		StatusCode: "405",
		StatusText: "Method Not Allowed",
		Headers: map[string]string{
			"Connection":     "close",
			"Content-Type":   "application/problem+json",
			"Content-Length": strconv.Itoa(len(body)),
			"Allow":          allowed,
		},
		Body: body,
	}

	return response, nil
}

func create500InternalServerError(detail string) (HTTPResponse, error) {
	problemBody := ProblemBody{
		Type:   "about:blank",
		Title:  "Internal Server Error",
		Status: 500,
		Detail: detail,
	}

	body, err := json.Marshal(problemBody)

	if err != nil {
		return HTTPResponse{}, fmt.Errorf("unable to marshal problem body: %w", err)
	}

	response := HTTPResponse{
		Version:    "HTTP/1.1",
		StatusCode: "500",
		StatusText: "Internal Server Error",
		Headers: map[string]string{
			"Connection":     "close",
			"Content-Type":   "application/problem+json",
			"Content-Length": strconv.Itoa(len(body)),
		},
		Body: body,
	}

	return response, nil
}

func create413PayloadTooLarge(maxSize int64) (HTTPResponse, error) {
	problemBody := ProblemBody{
		Type:   "about:blank",
		Title:  "Payload Too Large",
		Status: 413,
		Detail: fmt.Sprintf("Request body exceeds maximum size of %d bytes", maxSize),
	}

	body, err := json.Marshal(problemBody)

	if err != nil {
		return HTTPResponse{}, fmt.Errorf("unable to marshal problem body: %w", err)
	}

	response := HTTPResponse{
		Version:    "HTTP/1.1",
		StatusCode: "413",
		StatusText: "Payload Too Large",
		Headers: map[string]string{
			"Connection":     "close",
			"Content-Type":   "application/problem+json",
			"Content-Length": strconv.Itoa(len(body)),
		},
		Body: body,
	}

	return response, nil
}

func create304NotModified(etag string) HTTPResponse {
	headers := getCommonHeaders()
	headers["ETag"] = etag
	headers["X-Content-Type-Options"] = "nosniff"
	headers["X-Frame-Options"] = "DENY"
	headers["Referrer-Policy"] = "strict-origin-when-cross-origin"
	headers["Cache-Control"] = "max-age=86400" // 24 hours

	response := HTTPResponse{
		Version:    "HTTP/1.1",
		StatusCode: "304",
		StatusText: "Not Modified",
		Headers:    headers,
		Body:       []byte{}, // 304 responses have no body
	}

	return response
}
