package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type SearchResponse struct {
	Search       []MovieShort `json:"Search"`
	Response     string       `json:"Response"`
	TotalResults string       `json:"totalResults"`
}

type MovieShort struct {
	ImdbID string `json:"imdbID"`
	Title  string `json:"Title"`
	Year   string `json:"Year"`
}

type MovieDetails struct {
	Title    string `json:"Title"`
	Plot     string `json:"Plot"`
	Director string `json:"Director"`
}

var baseURL = "http://www.omdbapi.com/"

func main() {
	apiKey := loadAPIKey()
	reader := bufio.NewReader(os.Stdin)

	query := promptInitialSearch(reader)

	startREPL(query, apiKey, reader)
}

func loadAPIKey() string {
	_ = godotenv.Load() 

	apiKey := os.Getenv("OMDB_API_KEY")
	if apiKey == "" {
		fmt.Println("Error: OMDB_API_KEY environment variable is missing.")
		os.Exit(1)
	}

	return apiKey
}

func promptInitialSearch(reader *bufio.Reader) string {
	clearScreen()

	fmt.Println("=== CLI Movie Browser ===")
	fmt.Println("-----------------------------------")
	fmt.Print("Enter a movie to search for: ")

	query, _ := reader.ReadString('\n')
	query = strings.TrimSpace(query)

	if query == "" {
		fmt.Println("Search cannot be empty. Exiting.")
		os.Exit(1)
	}

	return query
}

func startREPL(query string, apiKey string, reader *bufio.Reader) {
	currentPage := 1

	for {
		clearScreen()

		fmt.Printf("Searching for '%s' (Page %d)...\n\n", query, currentPage)

		searchRes, err := fetchMovies(query, currentPage, apiKey)
		if err != nil {
			fmt.Printf("API Error: %v\n", err)
			os.Exit(1)
		}

		if searchRes.Response == "False" {
			fmt.Println("No movies found or end of results.")
			break
		}

		printSearchResults(searchRes, currentPage)

		var quit bool
		currentPage, quit = processCommand(apiKey, reader, currentPage)

		if quit {
			break
		}
	}
}

func processCommand(apiKey string, reader *bufio.Reader, currentPage int) (int, bool) {
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	lowerInput := strings.ToLower(input)

	switch lowerInput {
	case "q", "quit":
		fmt.Println("Goodbye!")
		return currentPage, true
	case "n", "next":
		currentPage++
	case "p", "prev":
		if currentPage > 1 {
			currentPage--
		}
	default:
		if strings.HasPrefix(lowerInput, "tt") {
			displayMovieDetails(input, apiKey, reader)
		} else {
			fmt.Println("Invalid command. Press Enter to continue.")
			reader.ReadString('\n')
		}
	}

	return currentPage, false
}

func fetchMovies(query string, page int, apiKey string) (*SearchResponse, error) {
	params := url.Values{}
	params.Add("apikey", apiKey)
	params.Add("s", query)
	params.Add("page", strconv.Itoa(page))

	reqURL := baseURL + "?" + params.Encode()

	res, err := http.Get(reqURL)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var searchRes SearchResponse
	if err := json.Unmarshal(body, &searchRes); err != nil {
		return nil, err
	}

	return &searchRes, nil
}

func displayMovieDetails(id string, apiKey string, reader *bufio.Reader) {
	clearScreen()
	fmt.Println("Fetching deep details...")

	params := url.Values{}
	params.Add("apikey", apiKey)
	params.Add("i", id)
	params.Add("plot", "full")

	reqURL := baseURL + "?" + params.Encode()

	res, err := http.Get(reqURL)
	if err != nil {
		fmt.Printf("Error fetching details: %v\n", err)
		return
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Printf("Error reading body: %v\n", err)
		return
	}

	var details MovieDetails
	if err := json.Unmarshal(body, &details); err != nil {
		fmt.Printf("Error parsing JSON: %v\n", err)
		return
	}

	clearScreen()

	fmt.Printf("MOVIE: %s\n", strings.ToUpper(details.Title))
	fmt.Printf("DIRECTOR: %s\n", details.Director)

	fmt.Println("-----------------------------------")

	fmt.Printf("PLOT:\n%s\n\n", details.Plot)

	fmt.Println("-----------------------------------")
	fmt.Print("Press Enter to return to the search list...")

	reader.ReadString('\n')
}

func printSearchResults(searchRes *SearchResponse, page int) {
	for _, m := range searchRes.Search {
		fmt.Printf("[ID: %-10s] %s (%s)\n", m.ImdbID, m.Title, m.Year)
	}

	fmt.Println("-----------------------------------")

	fmt.Printf("Page %d | Total Results: %s\n", page, searchRes.TotalResults)

	fmt.Println("Commands:")
	fmt.Println("[n]ext  -> Next page")
	fmt.Println("[p]rev  -> Previous page")
	fmt.Println("[q]uit  -> Exit")
	fmt.Println("[ID]    -> View movie details")

	fmt.Print("> ")
}

func clearScreen() {
	fmt.Print("\033[H\033[2J")
}