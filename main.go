// HTTP 1.1 compatible lightweight server
package main

import (
	"bufio"
	"compress/gzip"
	"fmt"
	"io"
	"log"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	MaxRequestBodySize = 10 * 1024 * 1024 // 10MB limit
	ReadTimeout        = 30 * time.Second // 30 second timeout
	WriteTimeout       = 30 * time.Second // 30 second timeout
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

	// Generate weak ETag based on file modification time and size
	etag := fmt.Sprintf(`W/"%x-%x"`, fileInfo.ModTime().Unix(), contentLength)

	headers := getCommonHeaders()
	headers["Content-Type"] = getMimeType(request.Path)
	headers["Content-Length"] = strconv.FormatInt(contentLength, 10)
	headers["X-Content-Type-Options"] = "nosniff"
	headers["X-Frame-Options"] = "DENY"
	headers["Referrer-Policy"] = "strict-origin-when-cross-origin"
	headers["Cache-Control"] = "max-age=86400" // 24 hours
	headers["ETag"] = etag

	response := HTTPResponse{
		Version:    "HTTP/1.1",
		StatusCode: "200",
		StatusText: "OK",
		Headers:    headers,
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

	// Generate weak ETag based on file modification time and size
	etag := fmt.Sprintf(`W/"%x-%x"`, fileInfo.ModTime().Unix(), contentLength)

	headers := getCommonHeaders()
	headers["Content-Type"] = getMimeType(request.Path)
	headers["Content-Length"] = strconv.FormatInt(contentLength, 10)
	headers["X-Content-Type-Options"] = "nosniff"
	headers["X-Frame-Options"] = "DENY"
	headers["Referrer-Policy"] = "strict-origin-when-cross-origin"
	headers["Cache-Control"] = "max-age=86400" // 24 hours
	headers["ETag"] = etag

	response := HTTPResponse{
		Version:    "HTTP/1.1",
		StatusCode: "200",
		StatusText: "OK",
		Headers:    headers,
		Body:       []byte{}, // Empty body for HEAD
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

		// Check request size limit
		if length > MaxRequestBodySize {
			return HTTPRequest{}, fmt.Errorf("request body size %d exceeds maximum allowed size %d", length, MaxRequestBodySize)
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
	startTime := time.Now()

	// Set connection timeouts
	connection.SetReadDeadline(time.Now().Add(ReadTimeout))
	connection.SetWriteDeadline(time.Now().Add(WriteTimeout))

	request, err := readHTTPRequest(connection)

	if err != nil {
		// Check if this is a request size limit error
		if strings.Contains(err.Error(), "exceeds maximum allowed size") {
			response, _ := create413PayloadTooLarge(MaxRequestBodySize)
			_, _ = connection.Write([]byte(response.String()))
			logSecurity(connection, "Request size limit exceeded", fmt.Sprintf("Max: %d bytes", MaxRequestBodySize))
		} else {
			response, _ := createBadRequest("unable to parse the request", fmt.Sprintf("Error while parsing the request: %s", err))
			_, _ = connection.Write([]byte(response.String()))
			logError(connection, "Request parsing failed", err.Error())
		}
		return
	}

	switch request.Method {
	case "GET":
		response, file, err := serveResource(request)

		// Handle conditional requests with ETag validation
		if err == nil && file != nil {
			if ifNoneMatch := request.Headers["if-none-match"]; ifNoneMatch != "" {
				currentETag := response.Headers["ETag"]
				if ifNoneMatch == currentETag {
					// Client has current version - send 304 Not Modified
					file.Close()
					response := create304NotModified(currentETag)
					_, _ = connection.Write([]byte(response.String()))
					logAccess(connection, request, "304", "0", false, time.Since(startTime))
					return
				}
			}
		}

		// Handle errors (404, etc.)
		if err != nil {
			_, _ = connection.Write([]byte(response.String()))
			logAccess(connection, request, response.StatusCode, strconv.Itoa(len(response.Body)), false, time.Since(startTime))
			logError(connection, "File not found", request.Path)
			return
		}

		// Handle compression for successful responses
		if file != nil {
			contentType := response.Headers["Content-Type"]
			acceptEncoding := request.Headers["accept-encoding"]

			if shouldCompress(contentType) && supportsGzip(acceptEncoding) {
				// Enable compression
				response.Headers["Content-Encoding"] = "gzip"
				delete(response.Headers, "Content-Length") // Can't predict compressed size

				// Send headers
				_, _ = connection.Write([]byte(response.String()))

				// Stream compressed content
				gzipWriter := gzip.NewWriter(connection)
				defer gzipWriter.Close()
				io.Copy(gzipWriter, file)
				file.Close()
				logAccess(connection, request, response.StatusCode, "compressed", true, time.Since(startTime))
				return
			}
		}

		// Normal uncompressed response
		_, _ = connection.Write([]byte(response.String()))
		if file != nil {
			defer file.Close()
			io.Copy(connection, file)
			logAccess(connection, request, response.StatusCode, response.Headers["Content-Length"], false, time.Since(startTime))
		}
		return
	case "HEAD":
		response, err := serveResourceHeaders(request)
		_, _ = connection.Write([]byte(response.String()))
		if err != nil {
			logError(connection, "HEAD request failed", err.Error())
		}
		logAccess(connection, request, response.StatusCode, response.Headers["Content-Length"], false, time.Since(startTime))
		return
	default:
		response, err := create501NotImplemented(request.Method)

		if err != nil {
			// Fallback to structured 500 response if JSON marshaling fails
			response, _ = create500InternalServerError("JSON marshaling failed")
			logError(connection, "JSON marshaling failed", request.Method)
		}

		_, _ = connection.Write([]byte(response.String()))
		logAccess(connection, request, response.StatusCode, strconv.Itoa(len(response.Body)), false, time.Since(startTime))
		logSecurity(connection, "Unsupported method attempted", request.Method)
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
