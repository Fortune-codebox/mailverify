package process

import (
	"fmt"
	"math"
	"sync"
	"time"

	"ex.com/verifier/emails"
	"ex.com/verifier/limiter"
	"ex.com/verifier/write"
	"github.com/schollz/progressbar/v3"
)

func ProcessingWorkersByBatch(batches [][]string, limiter *limiter.DomainLimiter, write *write.WriteFields, workers int, timeout int, retries int, outputFile string, jsonOutput string, txtOutput string) []emails.Result {
	results := []emails.Result{}

	// We start by loopoing through the batches
	for bIdx, batch := range batches {
		fmt.Printf("Processing batch %d/%d...\n", bIdx+1, len(batches))
		jobs := make(chan string, len(batch))
		resChan := make(chan emails.Result, len(batch))
		var wg sync.WaitGroup

		bar := progressbar.Default(int64(len(batch)))

		// after looping through each batch we start the workers
		for i := 1; i <= workers; i++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				//looping through the jobs which is a channel of strings in our case the channel of emails
				for email := range jobs {
					var valid bool
					//no of attempt is n times we try checking each based on the number of n = attempt
					for attempt := 0; attempt < retries; attempt++ {
						valid = emails.CheckEmail(email, time.Duration(timeout)*time.Second, limiter)
						if valid {
							break
						}
						time.Sleep(time.Duration(math.Pow(2, float64(attempt))) * 500 * time.Millisecond) // exponential backoff
					}
					resChan <- emails.Result{Email: email, Valid: valid}
					bar.Add(1)
				}
			}(i)
		}

		// feed jobs
		for _, email := range batch {
			jobs <- email
		}
		close(jobs)

		// wait and collect results
		wg.Wait()
		close(resChan)

		for r := range resChan {
			if r.Valid {
				results = append(results, r)
			}
		}

		// Write CSV
		if outputFile != "" {
			write.CSVWriterOutput(results)
		}

		// Optional JSON output
		if jsonOutput != "" {
			write.JSONWriterOutput(results)
		}

		// TXT Output (NEW)
		if txtOutput != "" {
			write.TEXTWriterOutput(results)
		}

	}

	return results

}
