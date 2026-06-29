package core

import "time"

type LogLine struct {
	Source    string
	Level     LogLvl
	Timestamp time.Time
	Message   string
	Data      map[string]any
}

type LogLvl string

const (
	Info  LogLvl = "INFO"
	Warn  LogLvl = "WARN"
	Error LogLvl = "ERROR"
)

func NewLogLine() {

}
