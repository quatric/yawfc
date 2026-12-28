package logging

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/logrusorgru/aurora/v3"
)

var (
	logDir   = "./logs"
	logLevel = 0
)

func SetLevel(level int) {
	logLevel = level
}

func SetOutput(output string) error {
	switch output {
	case "None":
		log.SetOutput(io.Discard)
	case "StdOut":
		log.SetOutput(os.Stdout)
	case "StdOutAndFile":
		if err := os.MkdirAll(logDir, 0700); err != nil {
			return err
		}

		time := time.Now()
		logFilePath := time.Format(logDir + "/2006-01-02-15-04-05.log")

		file, err := os.OpenFile(logFilePath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0600)
		if err != nil {
			return err
		}

		log.SetOutput(io.MultiWriter(os.Stdout, &cappedFile{file: file, left: maxLogFileSize}))
	default:
		return errors.New("invalid output value provided")
	}

	return nil
}

// Strangers decide much of what is logged, so one run may not fill the disk.
const maxLogFileSize = 1 << 30

type cappedFile struct {
	file *os.File
	left int
}

func (c *cappedFile) Write(p []byte) (int, error) {
	if len(p) > c.left {
		c.left = 0
		return len(p), nil
	}
	c.left -= len(p)
	return c.file.Write(p)
}

func Notice(module string, arguments ...any) {
	if logLevel < 1 {
		return
	}

	var finalStr string
	for _, argument := range arguments {
		finalStr += fmt.Sprint(argument)
		finalStr += " "
	}

	log.Printf(aurora.BrightGreen("N[%s]").String()+": %s", module, finalStr)
}

func Error(module string, arguments ...any) {
	// Sentry hears about an error whatever the log level, which only decides what is printed.
	if logLevel < 2 && !sentryOn.Load() {
		return
	}

	var finalStr string
	for _, argument := range arguments {
		finalStr += fmt.Sprint(argument)
		finalStr += " "
	}

	if module != "SENTRY" {
		captureError(module, finalStr)
	}
	if logLevel < 2 {
		return
	}

	log.Printf(aurora.BrightRed("E[%s]").String()+": %s", module, finalStr)
}

func Warn(module string, arguments ...any) {
	if logLevel < 3 {
		return
	}

	var finalStr string
	for _, argument := range arguments {
		finalStr += fmt.Sprint(argument)
		finalStr += " "
	}

	log.Printf(aurora.BrightYellow("W[%s]").String()+": %s", module, finalStr)
}

func Info(module string, arguments ...any) {
	if logLevel < 4 {
		return
	}

	var finalStr string
	for _, argument := range arguments {
		finalStr += fmt.Sprint(argument)
		finalStr += " "
	}

	log.Printf(aurora.BrightCyan("I[%s]").String()+": %s", module, finalStr)
}
