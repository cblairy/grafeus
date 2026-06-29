package ingestion

import (
	"errors"
	"log-engine/core"
	"strings"
	"time"
)

type Parser interface {
	Parse(line string) (core.LogLine, error)
}

type TextParser struct{}

func (p TextParser) Parse(line string) (core.LogLine, error) {
	parts := strings.SplitN(line, " ", 4)

	if len(parts) < 3 {
		return core.LogLine{}, errors.New("Format Error")
	}

	dateStr := parts[0]
	logLvl := parts[1]
	source := parts[2]
	msgStr := parts[3]

	parsedTime, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return core.LogLine{}, err
	}

	logLine := core.LogLine{
		Timestamp: parsedTime,
		Level:     core.LogLvl(logLvl),
		Source:    source,
		Message:   msgStr,
	}

	return logLine, nil
}
