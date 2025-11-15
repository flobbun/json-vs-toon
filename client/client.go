package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Response represents a standard API response
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// EndpointResult holds the result of fetching an endpoint
type EndpointResult struct {
	Endpoint     string
	Duration     time.Duration
	Status       int
	Success      bool
	DataSize     int
	ResponseBody string
	Error        error
}

func main() {
	baseURL := "http://localhost:8080"

	fmt.Println("=== API Performance Test ===")
	fmt.Println()

	// Test JSON endpoint
	jsonResult := fetchEndpoint(baseURL+"/api/getJSON", "JSON")

	// Test TOON endpoint
	toonResult := fetchEndpoint(baseURL+"/api/getTOON", "TOON")

	// Display results
	fmt.Println("\n=== Results Summary ===")
	fmt.Println()
	fmt.Println("=== JSON Results ===")
	fmt.Println()
	displayResult(jsonResult)
	fmt.Println()
	fmt.Println("=== TOON Results ===")
	fmt.Println()
	displayResult(toonResult)

	// Compare results
	fmt.Println("\n=== Comparison ===")
	if jsonResult.Error == nil && toonResult.Error == nil {
		diff := toonResult.Duration - jsonResult.Duration
		percentDiff := (float64(diff) / float64(jsonResult.Duration)) * 100

		if diff > 0 {
			fmt.Printf("JSON is %.2f%% faster (%.2fms difference)\n",
				percentDiff, float64(diff.Nanoseconds())/1e6)
		} else {
			fmt.Printf("TOON is %.2f%% faster (%.2fms difference)\n",
				-percentDiff, float64(-diff.Nanoseconds())/1e6)
		}

		fmt.Printf("\nData size comparison:\n")
		fmt.Printf("  JSON: %d bytes\n", jsonResult.DataSize)
		fmt.Printf("  TOON: %d bytes\n", toonResult.DataSize)
		sizeDiff := toonResult.DataSize - jsonResult.DataSize
		if sizeDiff > 0 {
			fmt.Printf("  TOON is %d bytes larger (%.2f%%)\n",
				sizeDiff, (float64(sizeDiff)/float64(jsonResult.DataSize))*100)
		} else {
			fmt.Printf("  TOON is %d bytes smaller (%.2f%%)\n",
				-sizeDiff, (float64(-sizeDiff)/float64(jsonResult.DataSize))*100)
		}
	}
}

// fetchEndpoint fetches an endpoint and measures the time taken
func fetchEndpoint(url, name string) EndpointResult {
	fmt.Printf("Fetching %s endpoint: %s\n", name, url)

	start := time.Now()

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Get(url)
	duration := time.Since(start)

	result := EndpointResult{
		Endpoint: name,
		Duration: duration,
		Error:    err,
	}

	if err != nil {
		fmt.Printf("  ❌ Error: %v\n", err)
		return result
	}
	defer resp.Body.Close()

	result.Status = resp.StatusCode

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		result.Error = err
		fmt.Printf("  ❌ Error reading response: %v\n", err)
		return result
	}

	result.DataSize = len(body)
	result.ResponseBody = string(body)

	// Parse JSON response (don't treat parsing errors as fatal)
	var apiResponse Response
	if err := json.Unmarshal(body, &apiResponse); err != nil {
		// Don't set result.Error for JSON parsing errors, just log a warning
		fmt.Printf("  ⚠️  Warning: Could not parse JSON response: %v\n", err)
		result.Success = false
	} else {
		result.Success = apiResponse.Success
	}

	return result
}

// displayResult displays the result of an endpoint fetch
func displayResult(result EndpointResult) {
	fmt.Printf("Endpoint: %s\n", result.Endpoint)
	if result.Error != nil && result.Status == 0 {
		// Only show error if it's a network/connection error
		fmt.Printf("  Status: Error\n")
		fmt.Printf("  Error: %v\n", result.Error)
	} else {
		fmt.Printf("  Status: %d %s\n", result.Status, http.StatusText(result.Status))
		fmt.Printf("  Duration: %s (%.2f ms)\n",
			result.Duration, float64(result.Duration.Nanoseconds())/1e6)
		fmt.Printf("  Data Size: %d bytes\n", result.DataSize)
		if result.Status != 0 {
			fmt.Printf("  Success: %v\n", result.Success)
		}

		// Print formatted response
		if result.ResponseBody != "" {
			fmt.Printf("  Response:\n")
			// Try to pretty-print JSON
			var jsonData interface{}
			if err := json.Unmarshal([]byte(result.ResponseBody), &jsonData); err == nil {
				// It's valid JSON, pretty print it
				prettyJSON, err := json.MarshalIndent(jsonData, "    ", "  ")
				if err == nil {
					fmt.Printf("    %s\n", string(prettyJSON))
				} else {
					fmt.Printf("    %s\n", result.ResponseBody)
				}
			} else {
				// Not JSON or invalid, print as-is
				fmt.Printf("    %s\n", result.ResponseBody)
			}
		}
	}
}
