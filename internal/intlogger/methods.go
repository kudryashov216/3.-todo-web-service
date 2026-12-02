package intlogger

import (
	"fmt"
	"os"
	"time"
)

func NewLogger(path string) Logger {

	logger := LLogger{Path: path}

	return &logger

}

func (l *LLogger) WriteLog(text string) error {

	fd, err := os.OpenFile(l.Path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)

	if err != nil {
		return err
	}

	defer fd.Close()

	text = fmt.Sprintf("[%s] INFO: %s", time.Now().Format(time.DateTime), text)
	fd.Write([]byte(text))

	return nil

}

func (l *LLogger) ReadLog() (string, error) {

	data, err := os.ReadFile(l.Path)

	if err != nil {
		return "", err
	}

	return string(data), nil
}

func (l *LLogger) CloseLog() {
	close(&l)
}

func close(l **LLogger) {

	l = nil
}
