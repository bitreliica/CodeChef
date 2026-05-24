package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	lowerChars   = "abcdefghijklmnopqrstuvwxyz"
	upperChars   = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digitChars   = "0123456789"
	specialChars = "!@#$%^&*()-_=+[]{}|;:,.<>?"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Welcome to the Random Password Generator")

	length := readInt(reader, "Enter password length (min 8) [Default 10]: ", 10)
	if length < 8 {
		fmt.Println("Length too short, defaulting to 8.")
		length = 8
	}

	useUpper := readBool(reader, "Include uppercase letters? (y/n) [Default y]: ", true)
	useDigits := readBool(reader, "Include digits? (y/n) [Default y]: ", true)
	useSymbols := readBool(reader, "Include symbols? (y/n) [Default n]: ", false)

	count := readInt(reader, "How many passwords to generate? [Default 1]: ", 1)
	if count < 1 {
		count = 1
	}

	outPath := readString(reader, "Save to file? (Enter filename) [Default: output_1.txt]: ", "output_1.txt")

	fmt.Println("\nGenerating...")

	err := generateAndSavePasswords(count, length, useUpper, useDigits, useSymbols, outPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Generation Error: %v\n", err)
		os.Exit(1)
	}
}

func randomCharFromSet(set string) byte {
	return set[rand.Intn(len(set))]
}

func shuffle(b []byte) {
	rand.Shuffle(len(b), func(i, j int) {
		b[i], b[j] = b[j], b[i]
	})
}

func generatePassword(length int, upper, digits, symbols bool) string {
	pool := lowerChars
	if upper {
		pool += upperChars
	}
	if digits {
		pool += digitChars
	}
	if symbols {
		pool += specialChars
	}

	var b []byte

	b = append(b, randomCharFromSet(lowerChars))
	if upper {
		b = append(b, randomCharFromSet(upperChars))
	}
	if digits {
		b = append(b, randomCharFromSet(digitChars))
	}
	if symbols {
		b = append(b, randomCharFromSet(specialChars))
	}

	for len(b) < length {
		b = append(b, randomCharFromSet(pool))
	}

	shuffle(b)

	return string(b)
}

func evaluateStrength(pwd string) int {
	score := 0

	if len(pwd) >= 8 {
		score++
	}
	if len(pwd) >= 10 {
		score++
	}
	
	if strings.ContainsAny(pwd, upperChars) {
		score++
	}
	if strings.ContainsAny(pwd, digitChars) {
		score++
	}
	if strings.ContainsAny(pwd, specialChars) {
		score++
	}

	return score
}

func generateAndSavePasswords(count, length int, upper, digits, symbols bool, outPath string) error {
	var sb strings.Builder

	for i := 0; i < count; i++ {
		pwd := generatePassword(length, upper, digits, symbols)
		strength := evaluateStrength(pwd)
		sb.WriteString(fmt.Sprintf("Password %d: %s (Strength: %d/5)\n", i+1, pwd, strength))
	}

	err := os.WriteFile(outPath, []byte(sb.String()), 0644)
	if err != nil {
		return err
	}

	fmt.Printf("Successfully saved %d password(s) to '%s'\n", count, outPath)
	return nil
}

func readString(reader *bufio.Reader, prompt string, defaultVal string) string {
	fmt.Print(prompt)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	if input == "" {
		return defaultVal
	}
	return input
}

func readInt(reader *bufio.Reader, prompt string, defaultVal int) int {
	input := readString(reader, prompt, "")
	if input == "" {
		return defaultVal
	}
	val, err := strconv.Atoi(input)
	if err != nil {
		fmt.Printf("Invalid number, using default (%d).\n", defaultVal)
		return defaultVal
	}
	return val
}

func readBool(reader *bufio.Reader, prompt string, defaultVal bool) bool {
	input := strings.ToLower(readString(reader, prompt, ""))
	if input == "" {
		return defaultVal
	}
	return input == "y" || input == "yes"
}