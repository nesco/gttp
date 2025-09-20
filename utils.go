package main

import (
	"path/filepath"
	"strings"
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
