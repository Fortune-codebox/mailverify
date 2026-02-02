package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"

	"ex.com/verifier/emails"
	"ex.com/verifier/limiter"
	"ex.com/verifier/process"
	"ex.com/verifier/write"
)

func main() {
	inputFile := flag.String("file", "emails.txt", "Input file with emails")
	outputFile := flag.String("output", "", "Output CSV file")
	jsonOutput := flag.String("json", "", "Optional JSON output file")
	workers := flag.Int("workers", 0, "Number of concurrent workers (0 = auto-detect)")
	timeout := flag.Int("timeout", 10, "SMTP connection timeout in seconds")
	retries := flag.Int("retries", 3, "Number of retries for failed checks")
	batchSize := flag.Int("batch", 1000, "Batch size for large files")
	logFile := flag.String("log", "email-checker.log", "Log file")
	domainLimit := flag.Int("domain-limit", 2, "Max concurrent connections per domain")
	txtOutput := flag.String("txt", "output.txt", "Optional TXT output file (one email per line)")
	flag.Parse()

	// Auto-detect workers based on CPU if 0
	if *workers <= 0 {
		*workers = runtime.NumCPU() * 2
		fmt.Printf("Auto-detected workers: %d\n", *workers)
	}

	// Setup logging
	logF, err := os.OpenFile(*logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Fatalf("Failed to open log file: %v", err)
	}
	defer logF.Close()
	log.SetOutput(logF)

	batches, err := emails.ReadEmails(*inputFile, *batchSize)
	if err != nil {
		log.Fatalf("Failed to read input file: %v", err)
	}

	limiter := limiter.NewDomainLimiter(*domainLimit)
	internalWriter := write.New(*outputFile, *jsonOutput, *txtOutput)
	//
	results := process.ProcessingWorkersByBatch(batches, limiter, internalWriter, *workers, *timeout, *retries, *outputFile, *jsonOutput, *txtOutput)

	fmt.Printf("\nValidation complete! %d valid emails saved to %s\n", len(results), *outputFile)

}
