package main

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/valyala/fasthttp"
)

const (
	apiURL      = "https://pirowex.com/api/mammoth/games/plinko"
	token       = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ0eXBlIjoibG9naW4iLCJ1c2VySWQiOiI3MzY0NjgxOTg0MTc1NTA2MDI2In0.C-o05PsUgYHRCbxhKBkytOtJ3wwKqpKBTw1Yq1kdzhc"
	jsonPayload = `{"bet":500,"rows":16,"risk":"high"}`
	numThreads  = 20
	numRequests = 5000000000

	colorRed   = "\033[31m"
	colorGreen = "\033[32m"
	colorReset = "\033[0m"
)

type PlinkoResponse struct {
	Success bool `json:"success"`
	Data    struct {
		Rows      int     `json:"rows"`
		Risk      string  `json:"risk"`
		Bet       float64 `json:"bet"`
		X         float64 `json:"x"`
		WinAmount float64 `json:"winAmount"`
	} `json:"data"`
}

func createDirectClient() *fasthttp.Client {
	return &fasthttp.Client{
		MaxConnsPerHost:     50,
		MaxIdleConnDuration: time.Minute * 5,
		MaxConnDuration:     time.Minute * 10,
		ReadTimeout:         time.Second * 15,
		WriteTimeout:        time.Second * 15,
		MaxConnWaitTimeout:  time.Second * 5,
	}
}

func makeRequest(client *fasthttp.Client, threadID int) {
	for i := 0; i < numRequests; i++ {
		req := fasthttp.AcquireRequest()
		resp := fasthttp.AcquireResponse()
		defer fasthttp.ReleaseRequest(req)
		defer fasthttp.ReleaseResponse(resp)

		// Set URL and method
		req.SetRequestURI(apiURL)
		req.Header.SetMethod("POST")

		// Set headers
		req.Header.Set("accept", "*/*")
		req.Header.Set("accept-language", "en-US,en;q=0.9")
		req.Header.Set("authorization", token)
		req.Header.Set("content-type", "application/json")
		req.Header.Set("connection", "keep-alive")
		req.Header.Set("cookie", fmt.Sprintf("token=%s; sideOpen=true", token))
		req.Header.Set("origin", "https://pirowex.com")
		req.Header.Set("priority", "u=1, i")
		req.Header.Set("referer", "https://pirowex.com/w/games/plinko/")
		req.Header.Set("sec-ch-ua", `"Not;A=Brand";v="99", "Google Chrome";v="139", "Chromium";v="139"`)
		req.Header.Set("sec-ch-ua-mobile", "?0")
		req.Header.Set("sec-ch-ua-platform", `"Windows"`)
		req.Header.Set("sec-fetch-dest", "empty")
		req.Header.Set("sec-fetch-mode", "cors")
		req.Header.Set("sec-fetch-site", "same-origin")
		req.Header.Set("user-agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/139.0.0.0 Safari/537.36")

		// Set JSON body
		req.SetBodyString(jsonPayload)

		// Retry logic with exponential backoff
		maxRetries := 5
		var err error
		for retry := 0; retry <= maxRetries; retry++ {
			err = client.Do(req, resp)
			if err == nil {
				break
			}

			// Exponential backoff: 200ms, 400ms, 800ms, 1600ms, 3200ms
			if retry < maxRetries {
				backoffTime := time.Duration(200*(1<<retry)) * time.Millisecond
				time.Sleep(backoffTime)
			}
		}

		if err != nil {
			log.Printf("Thread %d, Request %d failed after %d retries: %v", threadID, i+1, maxRetries, err)
			continue
		}

		// Parse and display response
		statusCode := resp.StatusCode()
		if statusCode == 200 {
			var plinkoResp PlinkoResponse
			if err := json.Unmarshal(resp.Body(), &plinkoResp); err != nil {
				log.Printf("Thread %d, Request %d: Failed to parse JSON: %v", threadID, i+1, err)
				continue
			}

			if plinkoResp.Success {
				bet := plinkoResp.Data.Bet
				winAmount := plinkoResp.Data.WinAmount
				multiplier := plinkoResp.Data.X
				difference := winAmount - bet

				if difference > 0 {
					// Profit - green
					fmt.Printf("%sThread %d, Request %d: +%.2f (%.2fx)%s\n",
						colorGreen, threadID, i+1, difference, multiplier, colorReset)
				} else {
					// Loss - red
					// fmt.Printf("%sThread %d, Request %d: %.2f (%.2fx)%s\n",
					// 	colorRed, threadID, i+1, difference, multiplier, colorReset)
				}
			} else {
				fmt.Printf("Thread %d, Request %d: API returned success=false\n", threadID, i+1)
			}
		} else {
			//fmt.Printf("Thread %d, Request %d: Status %d\n", threadID, i+1, statusCode)
		}
	}
}

func main() {
	fmt.Printf("Starting %d threads, each making %d requests...\n", numThreads, numRequests)

	// Use direct connection only
	client := createDirectClient()
	var wg sync.WaitGroup
	for i := 0; i < numThreads; i++ {
		wg.Add(1)
		go func(threadID int) {
			defer wg.Done()
			makeRequest(client, threadID)
		}(i + 1)
	}
	wg.Wait()
}
