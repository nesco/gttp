package main

import (
	"fmt"
	"log"
	"net"
	"path/filepath"
	"strings"
	"time"
)

func getMimeType(filePath string) string {
	ext := strings.ToLower(filepath.Ext(filePath))

	mimeTypes := map[string]string{
		".html":  "text/html; charset=utf-8",
		".htm":   "text/html; charset=utf-8",
		".css":   "text/css; charset=utf-8",
		".js":    "application/javascript; charset=utf-8",
		".json":  "application/json; charset=utf-8",
		".xml":   "application/xml; charset=utf-8",
		".txt":   "text/plain; charset=utf-8",
		".png":   "image/png",
		".jpg":   "image/jpeg",
		".jpeg":  "image/jpeg",
		".gif":   "image/gif",
		".svg":   "image/svg+xml",
		".ico":   "image/x-icon",
		".pdf":   "application/pdf",
		".zip":   "application/zip",
		".woff":  "font/woff",
		".woff2": "font/woff2",
		".ttf":   "font/ttf",
		".otf":   "font/otf",
	}

	if mimeType, exists := mimeTypes[ext]; exists {
		return mimeType
	}

	// Default to octet-stream for unknown files
	return "application/octet-stream"
}

// shouldCompress determines if a content type should be compressed
func shouldCompress(contentType string) bool {
	compressibleTypes := []string{
		"text/html", "text/css", "text/javascript",
		"application/javascript", "application/json",
		"text/plain", "text/xml", "application/xml",
		"image/svg+xml",
	}

	for _, t := range compressibleTypes {
		if strings.Contains(contentType, t) {
			return true
		}
	}
	return false
}

// supportsGzip checks if client accepts gzip encoding
func supportsGzip(acceptEncoding string) bool {
	return strings.Contains(strings.ToLower(acceptEncoding), "gzip")
}

// getClientIP extracts the client IP address from connection
func getClientIP(conn net.Conn) string {
	if addr := conn.RemoteAddr(); addr != nil {
		if tcpAddr, ok := addr.(*net.TCPAddr); ok {
			return tcpAddr.IP.String()
		}
		return addr.String()
	}
	return "unknown"
}

// logAccess logs in Combined Log Format (Apache/Nginx standard)
// Format: remote_addr - - [time_local] "request" status body_bytes_sent "referer" "user_agent" compression time_taken
func logAccess(conn net.Conn, request HTTPRequest, statusCode, responseSize string, compressed bool, duration time.Duration) {
	clientIP := getClientIP(conn)
	timestamp := time.Now().Format("02/Jan/2006:15:04:05 -0700")

	referer := request.Headers["referer"]
	if referer == "" {
		referer = "-"
	}

	userAgent := request.Headers["user-agent"]
	if userAgent == "" {
		userAgent = "-"
	}

	compression := "-"
	if compressed {
		compression = "gzip"
	}

	requestLine := fmt.Sprintf("%s %s %s", request.Method, request.Target, request.Version)

	log.Printf(`%s - - [%s] "%s" %s %s "%s" "%s" %s %.3fs`,
		clientIP, timestamp, requestLine, statusCode, responseSize,
		referer, userAgent, compression, duration.Seconds())
}

// logError logs error events with context
func logError(conn net.Conn, event, details string) {
	clientIP := getClientIP(conn)
	log.Printf("ERROR: %s - %s (IP: %s)", event, details, clientIP)
}

// logSecurity logs security-related events
func logSecurity(conn net.Conn, event, details string) {
	clientIP := getClientIP(conn)
	log.Printf("SECURITY: %s - %s (IP: %s)", event, details, clientIP)
}
