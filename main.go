// HTTP 1.1 compatible lightweigth server
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
)

type HTTPRequest struct {
	Method  string
	Target  string
	Version string
	Headers map[string]string
	Body    []byte
}

type HTTPResponse struct {
	Version    string
	StatusCode string
	StatusText string
	Headers    map[string]string
	Body       []byte
}

func readHTTPRequest(connection net.Conn) (HTTPRequest, error) {
	var err error
	// Simple state machine that processe acceptable HTTPRequest from a connection
	reader := bufio.NewReader(connection)

	// Process the request line
	requestLine, _ := reader.ReadString('\n')
	parts := strings.SplitN(strings.TrimSpace(requestLine), " ", 3)
	httpRequest := HTTPRequest{
		Method:  parts[0],
		Target:  parts[1],
		Version: parts[2],
		Headers: map[string]string{},
	}

	// Process the headers
	for {
		headerLine, _ := reader.ReadString('\n')
		headerLine = strings.TrimSpace(headerLine)

		if headerLine == "" {
			break
		}

		keyValue := strings.SplitN(headerLine, ":", 2)
		if len(keyValue) == 2 {
			httpRequest.Headers[strings.TrimSpace(keyValue[0])] = strings.TrimSpace(keyValue[1])
		} else {
			err = errors.New("Ill formatted header")
		}

		if contentLength, ok := httpRequest.Headers["Content-Length"]; ok {
			length, _ := strconv.Atoi(contentLength)
			bodyBuffer := make([]byte, length)
			_, err := io.ReadFull(reader, bodyBuffer)

			if err != nil {
				panic(err)
			}

			httpRequest.Body = bodyBuffer
		}

	}

	return httpRequest, err
}

func handleConnection(connection net.Conn) {
	defer connection.Close()

	scanner := bufio.NewScanner(connection)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println("Received: ", line)

		_, err := connection.Write([]byte("Echo: " + line + "\n"))
		if err != nil {
			fmt.Println("Error writing: ", err)
			return
		}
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
