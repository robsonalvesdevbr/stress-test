package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"sort"
	"sync"
	"time"
)

type result struct {
	statusCode int
	err        error
}

func main() {
	url := flag.String("url", "", "URL do serviço a ser testado")
	requests := flag.Int("requests", 0, "Número total de requisições")
	concurrency := flag.Int("concurrency", 1, "Número de chamadas simultâneas")
	flag.Parse()

	if *url == "" {
		fmt.Fprintln(os.Stderr, "erro: --url é obrigatório")
		os.Exit(1)
	}
	if *requests < 1 {
		fmt.Fprintln(os.Stderr, "erro: --requests deve ser >= 1")
		os.Exit(1)
	}
	if *concurrency < 1 {
		fmt.Fprintln(os.Stderr, "erro: --concurrency deve ser >= 1")
		os.Exit(1)
	}

	jobs := make(chan struct{}, *requests)
	results := make(chan result, *requests)

	for i := 0; i < *requests; i++ {
		jobs <- struct{}{}
	}
	close(jobs)

	client := &http.Client{Timeout: 30 * time.Second}

	var wg sync.WaitGroup
	start := time.Now()

	for i := 0; i < *concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				resp, err := client.Get(*url)
				if err != nil {
					results <- result{err: err}
					continue
				}
				resp.Body.Close()
				results <- result{statusCode: resp.StatusCode}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	statusCounts := make(map[int]int)
	var ok200, networkErrors int

	for r := range results {
		if r.err != nil {
			networkErrors++
			continue
		}
		statusCounts[r.statusCode]++
		if r.statusCode == http.StatusOK {
			ok200++
		}
	}

	elapsed := time.Since(start)
	total := *requests

	fmt.Println("========================================")
	fmt.Println("         STRESS TEST - RELATÓRIO")
	fmt.Println("========================================")
	fmt.Printf("Tempo total:          %s\n", elapsed.Round(time.Millisecond))
	fmt.Printf("Total de requisições: %d\n", total)
	fmt.Printf("Requisições com 200:  %d\n", ok200)
	if networkErrors > 0 {
		fmt.Printf("Erros de rede:        %d\n", networkErrors)
	}

	if len(statusCounts) > 0 {
		fmt.Println()
		fmt.Println("Distribuição de status:")
		codes := make([]int, 0, len(statusCounts))
		for code := range statusCounts {
			codes = append(codes, code)
		}
		sort.Ints(codes)
		for _, code := range codes {
			fmt.Printf("  %d: %d\n", code, statusCounts[code])
		}
	}
	fmt.Println("========================================")
}
