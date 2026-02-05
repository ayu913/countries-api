package logger

import "log"

// Very small logger wrapper — replaceable in future.
func Info(msg string)  { log.Println("INFO:", msg) }
func Error(msg string) { log.Println("ERR:", msg) }
