package logger

import (
	"log"
)

// Info prints info logs (simple wrapper).
func Info(msg string) {
	log.Printf("[INFO] %s\n", msg)
}

// Error prints error logs.
func Error(msg string) {
	log.Printf("[ERROR] %s\n", msg)
}
