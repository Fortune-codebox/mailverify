package emails

import (
	"bufio"
	"net"
	"net/smtp"
	"os"
	"strings"
	"time"

	"ex.com/verifier/limiter"
)

// Result holds the validation result for an email
type Result struct {
	Email string `json:"email"`
	Valid bool   `json:"valid"`
}

func CheckEmail(email string, timeout time.Duration, limiter *limiter.DomainLimiter) bool {
	resultChan := make(chan bool, 1)

	go func() {
		resultChan <- checkEmailSMTP(email, timeout, limiter)
	}()

	select {
	case result := <-resultChan:
		return result
	case <-time.After(timeout):
		return false // HARD abort (unknown / timeout)
	}
}

func checkEmailSMTP(email string, timeout time.Duration, limiter *limiter.DomainLimiter) bool {
	email = strings.TrimSpace(email)

	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return false
	}
	domain := parts[1]

	// Domain throttling
	limiter.Acquire(domain)
	success := false
	defer func() {
		limiter.Release(domain, success)
	}()

	// MX lookup
	mxRecords, err := net.LookupMX(domain)
	if err != nil || len(mxRecords) == 0 {
		return false
	}

	mxHost := strings.TrimSuffix(mxRecords[0].Host, ".")

	// TCP connect with timeout
	conn, err := net.DialTimeout("tcp", mxHost+":25", timeout)
	if err != nil {
		return false
	}
	defer conn.Close()

	// HARD socket deadline (covers entire session)
	_ = conn.SetDeadline(time.Now().Add(timeout))

	// SMTP client
	client, err := smtp.NewClient(conn, mxHost)
	if err != nil {
		return false
	}
	defer client.Close()

	// SMTP handshake
	if err := client.Hello("localhost"); err != nil {
		return false
	}

	// MAIL FROM (null sender is safest)
	if err := client.Mail("<>"); err != nil {
		return false
	}

	// Short RCPT deadline (anti-stall)
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))

	if err := client.Rcpt(email); err != nil {
		return false
	}

	success = true
	return true
}

// readEmails reads emails from a file in batches
func ReadEmails(filename string, batchSize int) ([][]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var batches [][]string
	scanner := bufio.NewScanner(file)
	batch := []string{}
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			batch = append(batch, line)
			if len(batch) >= batchSize {
				batches = append(batches, batch)
				batch = []string{}
			}
		}
	}
	if len(batch) > 0 {
		batches = append(batches, batch)
	}
	return batches, scanner.Err()
}
