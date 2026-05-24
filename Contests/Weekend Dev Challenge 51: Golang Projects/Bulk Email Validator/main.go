package main

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"net"
	"os"
	"regexp"
	"strings"
	"sync"
)

type ValidationResult struct {
	Email       string
	SyntaxValid bool
	MXValid     bool
	Deliverable bool
}

func main() {
	fmt.Println("=== Bulk Email Validator ===")

	emails := loadEmailsFromFile("emails.txt")
	if len(emails) == 0 {
		fmt.Println("No emails found to process. Exiting.")
		os.Exit(0)
	}

	fmt.Printf("Found %d emails to process.\n\n", len(emails))
	fmt.Println("Starting concurrent validation...")

	results := processEmailsConcurrent(emails)

	fmt.Printf("\nValidation complete. Processed %d emails\n\n", len(results))

	fmt.Println("Exporting report to results.csv...")
	err := exportToCSV(results, "results.csv")
	if err != nil {
		fmt.Printf("Error saving report: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Success. Report saved.")
}

func loadEmailsFromFile(filename string) []string {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	var emails []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			emails = append(emails, line)
		}
	}

	return emails
}

func checkSyntax(email string) bool {
	re := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	return re.MatchString(email)
}

func checkDomain(email string) bool {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return false
	}

	domain := parts[1]
	mxRecords, err := net.LookupMX(domain)
	if err != nil || len(mxRecords) == 0 {
		return false
	}

	return true
}

func validateEmail(email string) ValidationResult {
	result := ValidationResult{
		Email:       email,
		SyntaxValid: false,
		MXValid:     false,
		Deliverable: false,
	}

	if !checkSyntax(email) {
		return result
	}
	result.SyntaxValid = true

	if !checkDomain(email) {
		return result
	}
	result.MXValid = true

	result.Deliverable = true
	return result
}

func processEmailsConcurrent(emails []string) []ValidationResult {
	var results []ValidationResult
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, email := range emails {
		wg.Add(1)
		
		go func(e string) {
			defer wg.Done()
			
			res := validateEmail(e)
			
			mu.Lock()
			results = append(results, res)
			mu.Unlock()
		}(email)
	}

	wg.Wait()

	return results
}

func exportToCSV(results []ValidationResult, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	header := []string{"Email", "SyntaxValid", "MXValid", "Deliverable"}
	if err := writer.Write(header); err != nil {
		return err
	}

	for _, res := range results {
		row := []string{
			res.Email,
			fmt.Sprint(res.SyntaxValid),
			fmt.Sprint(res.MXValid),
			fmt.Sprint(res.Deliverable),
		}
		
		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}