package main

import (
	"fmt"
	"math"
	"net/http"
)

func stressHandler(w http.ResponseWriter, r *http.Request) {
	// CPU-intensive: compute primes up to 1,000,000 huh
	count := 0
	for i := 2; i < 1_000_000; i++ {
		isPrime := true
		for j := 2; j <= int(math.Sqrt(float64(i))); j++ {
			if i%j == 0 {
				isPrime = false
				break
			}
		}
		if isPrime {
			count++
		}
	}
	fmt.Fprintf(w, "Done. Primes found: %d\n", count)
}

func main() {
	http.HandleFunc("/stress", stressHandler)
	fmt.Println("Server listening on :8080")
	http.ListenAndServe(":8080", nil)
}
