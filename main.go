package main

import (
	"fmt"
	"sync"
	"time"
	"math/rand"
)

func ScrapeAll(targets []string) map[string]int {
	
	results := make(map[string]int)
	
	// TODO: Initialize WaitGroup and Mutex
	var wg sync.WaitGroup
	var mu sync.Mutex
	
	for _, target := range targets {
		// TODO: Increment WaitGroup
		wg.Add(1)
		go func(t string) {
			// TODO: Ensure WaitGroup decrements at the end
			defer wg.Done()
			// Simulate API Latency
			time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
			val := rand.Intn(100)

			// TODO: Use Mutex to safely write 'val' to 'results[t]'
			mu.Lock()
			results[t] = val
			mu.Unlock()
			fmt.Printf("Scraped %s: %d\n", t, val)
		}(target)
	}

	// TODO: Wait for all goroutines to finish
	wg.Wait()
	return results
}

func main() {
	targets := []string{"auth-service", "db-cluster", "api-gateway", "cache-node"}
	data := ScrapeAll(targets)
	fmt.Println("Scrape Results:", data)
}