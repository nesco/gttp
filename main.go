// HTTP 1.1 compatible lightweight server
package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
)

func serveResource(request HTTPRequest) (HTTPResponse, *os.File, error) {

	if request.Path == "" || request.Path == "/" {
		request.Path = "/index.html"
	}

	filePath := "./resources" + request.Path

	fileInfo, errInfo := os.Stat(filePath)
	file, errFile := os.Open(filePath)

	if errInfo != nil || errFile != nil {
		log.Printf("File not found: %s (requested by %s %s)\n", request.Path, request.Method, request.Target)
		response, _ := create404NotFound(request.Path)
		return response, nil, fmt.Errorf("unable to access file at path: %s, because: %w", request.Path, errFile)
	}

	contentLength := fileInfo.Size()

	response := HTTPResponse{
		Version:    "HTTP/1.1",
		StatusCode: "200",
		StatusText: "OK",
		Headers: map[string]string{
			"Content-Type":   getMimeType(request.Path),
			"Content-Length": strconv.FormatInt(contentLength, 10),
		},
	}

	return response, file, nil

}

func serveResourceHeaders(request HTTPRequest) (HTTPResponse, error) {
	if request.Path == "" || request.Path == "/" {
		request.Path = "/index.html"
	}
	filePath := "./resources" + request.Path

	// Check if file exists and get its size using os.Stat
	fileInfo, err := os.Stat(filePath)

	if err != nil {
		log.Printf("File not found: %s (requested by %s %s)\n", request.Path, request.Method, request.Target)
		response, _ := create404NotFound(request.Path)
		response.Body = []byte{} // Empty body for HEAD
		return response, fmt.Errorf("unable to access file at path: %s, because: %w", request.Path, err)
	}

	// File exists, get its size without reading content
	contentLength := fileInfo.Size()

	response := HTTPResponse{
		Version:    "HTTP/1.1",
		StatusCode: "200",
		StatusText: "OK",
		Headers: map[string]string{
			"Content-Type":   getMimeType(request.Path),
			"Content-Length": strconv.FormatInt(contentLength, 10),
		},
		Body: []byte{}, // Empty body for HEAD
	}

	return response, nil
}

func readHTTPRequest(connection net.Conn) (HTTPRequest, error) {
	var err error
	// Simple state machine that processes acceptable HTTPRequest from a connection
	reader := bufio.NewReader(connection)

	// Process the request line
	requestLine, err := reader.ReadString('\n')

	if err != nil {
		return HTTPRequest{}, fmt.Errorf("failed reading the request line: %w", err)
	}

	parts := strings.SplitN(strings.TrimSpace(requestLine), " ", 3)

	// Parse the target URL to extract path and query parameters
	parsedURL, err := url.Parse(parts[1])
	if err != nil {
		return HTTPRequest{}, fmt.Errorf("failed parsing target URL: %w", err)
	}

	// Extract query parameters
	queryParams := make(map[string]string)
	for key, values := range parsedURL.Query() {
		if len(values) > 0 {
			queryParams[key] = values[0] // Take first value if multiple
		}
	}

	httpRequest := HTTPRequest{
		Method:      parts[0],
		Target:      parts[1],
		Path:        parsedURL.Path,
		QueryParams: queryParams,
		Version:     parts[2],
		Headers:     map[string]string{},
	}

	// Process the headers until blank line
	for {
		headerLine, err := reader.ReadString('\n')

		if err != nil {
			return HTTPRequest{}, fmt.Errorf("failed reading header line: %w", err)
		}

		headerLine = strings.TrimSpace(headerLine)

		if headerLine == "" {
			break
		}

		keyValue := strings.SplitN(headerLine, ":", 2)

		if len(keyValue) != 2 {
			return HTTPRequest{}, fmt.Errorf("ill-formatted header: %q", headerLine)
		}

		headerKey := strings.ToLower(strings.TrimSpace(keyValue[0]))
		headerValue := strings.TrimSpace(keyValue[1])

		httpRequest.Headers[headerKey] = headerValue

	}

	if contentLength, ok := httpRequest.Headers["content-length"]; ok {
		length, err := strconv.Atoi(contentLength)

		if err != nil {
			return HTTPRequest{}, fmt.Errorf("failed reading content-length: %w", err)
		}

		if length > 0 {

			bodyBuffer := make([]byte, length)
			_, err := io.ReadFull(reader, bodyBuffer)

			if err != nil {
				return HTTPRequest{}, fmt.Errorf("failed reading the body: %w", err)
			}
			httpRequest.Body = bodyBuffer
		}

	}

	return httpRequest, nil
}

func handleConnection(connection net.Conn) {
	defer connection.Close()

	request, err := readHTTPRequest(connection)

	if err != nil {
		response, _ := createBadRequest("unable to parse the request", fmt.Sprintf("Error while parsing the request: %s", err))
		_, _ = connection.Write([]byte(response.String()))
		return
	}

	log.Printf("Received request: %s %s %s \n", request.Method, request.Target, request.Version)
	switch request.Method {
	case "GET":
		response, file, _ := serveResource(request)
		_, _ = connection.Write([]byte(response.String()))
		if file != nil {
			defer file.Close()
			io.Copy(connection, file)
		}
		return
	case "HEAD":
		response, _ := serveResourceHeaders(request)
		_, _ = connection.Write([]byte(response.String()))
		return
	default:
		response, err := create501NotImplemented(request.Method)

		if err != nil {
			// Fallback to structured 500 response if JSON marshaling fails
			response, _ = create500InternalServerError("JSON marshaling failed")
		}

		_, _ = connection.Write([]byte(response.String()))
		return
	}

}

func main() {
	// 1. Listen on a port for connections
	ln, err := net.Listen("tcp", ":8080")

	if err != nil {
		fmt.Printf("Encountered error upon listening: %s", err.Error())
		panic(err)
	}

	defer ln.Close()

	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Printf("Encountered error upon accepting a TCP request: %s", err.Error())
			panic(err)
		}

		go handleConnection(conn)
	}

}
