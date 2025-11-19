package postfixmetrics

import (
	"bytes"
	"log"
	"os/exec"
)

type Data struct {
	MailQueueLength int
}

type Fetcher interface {
	FetchMetrics() (Data, error)
}

type processFetcher struct {
}

func NewFetcher() Fetcher {
	return &processFetcher{}
}

func (p *processFetcher) FetchMetrics() (Data, error) {
	log.Println("Fetch postqueue output")
	output, err := exec.Command("postqueue", "-j").Output()

	if err != nil {
		return Data{}, err
	}

	log.Println("Analyze output")
	lines := bytes.Split(output, []byte("\n"))

	return Data{
		MailQueueLength: len(lines) - 1, // The last line also has ends by a newline character
	}, nil
}
