package main

import (
	"log"
	"strings"
)

func panicIfErr(title string, err error) {
	if err != nil {
		log.Fatalf("%s error: %v \n", title, err)
	}
}

func inferMIMEType(uri string) string {
	lower := strings.ToLower(uri)
	switch {
	case strings.HasSuffix(lower, ".pdf"):
		return "application/pdf"
	case strings.HasSuffix(lower, ".md"):
		return "text/markdown"
	case strings.HasSuffix(lower, ".txt"):
		return "text/plain"
	default:
		return "text/plain"
	}
}
