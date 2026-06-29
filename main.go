package main

import (
	"bufio"
	"fmt"
	"log-engine/core"
	"log-engine/engine"
	"log-engine/ingestion"
	"os"
)

func main() {
	file, err := os.Open("./log.mock.txt")

	if err != nil {
		fmt.Println("09876", err)
		return
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	parser := ingestion.TextParser{}
	statsStore := engine.StatsStore{}

	for scanner.Scan() {
		textParserChannel := ch <-chan parser.Parse(scanner.Text())
		go engine.StartEngine(textParserChannel, &stats)

	}



}
