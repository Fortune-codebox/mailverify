package write

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"ex.com/verifier/emails"
)

type WriteFields struct {
	CSVOutput  string
	JSONOutput string
	TextOutput string
}

func (write WriteFields) CSVWriterOutput(results []emails.Result) {

	// Write CSV
	outFile, err := os.Create(write.CSVOutput)
	if err != nil {
		log.Fatalf("Failed to create CSV file: %v", err)
	}
	defer outFile.Close()
	writer := csv.NewWriter(outFile)
	defer writer.Flush()
	for _, r := range results {
		writer.Write([]string{r.Email})
	}

	fmt.Printf("TXT output saved to %s\n", write.CSVOutput)

}

func (write WriteFields) JSONWriterOutput(results []emails.Result) {

	jsonF, err := os.Create(write.JSONOutput)
	if err != nil {
		log.Fatalf("Failed to create JSON file: %v", err)
	}
	defer jsonF.Close()
	enc := json.NewEncoder(jsonF)
	enc.SetIndent("", "  ")
	enc.Encode(results)

	fmt.Printf("TXT output saved to %s\n", write.JSONOutput)
}

func (write WriteFields) TEXTWriterOutput(results []emails.Result) {
	txtF, err := os.Create(write.TextOutput)
	if err != nil {
		log.Fatalf("Failed to create TXT file: %v", err)
	}
	defer txtF.Close()

	writer := bufio.NewWriter(txtF)
	for _, r := range results {
		writer.WriteString(r.Email + "\n")
	}
	writer.Flush()

	fmt.Printf("TXT output saved to %s\n", write.TextOutput)
}

func New(csvoutput, jsonoutput, textoutput string) *WriteFields {
	return &WriteFields{
		CSVOutput:  csvoutput,
		JSONOutput: jsonoutput,
		TextOutput: textoutput,
	}
}
