package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return nil
	}

	slice := make([]int, size)

	for i := 0; i < size; i++ {
		slice[i] = rand.Int()
	}
	return slice
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	maxi := data[0]
	for _, num := range data {
		if num > maxi {
			maxi = num
		}
	}
	return maxi
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}
	var wg sync.WaitGroup
	maxiSlice := make([]int, CHUNKS)
	maxInt := maxiSlice[0]
	for i := 0; i < CHUNKS; i++ {
		lenSlice := len(data) / CHUNKS
		firstInd := i * lenSlice
		lastInd := firstInd + lenSlice
		if lastInd > len(data) {
			lastInd = len(data)
		}
		part := data[firstInd:lastInd]
		partInd := i

		wg.Add(1)
		go func(part []int) {
			defer wg.Done()
			if len(part) == 0 {
				return
			}

			maxi := part[0]
			for _, num := range part {
				if num > maxi {
					maxi = num
				}
			}
			maxiSlice[partInd] = maxi
		}(part)
	}
	wg.Wait()

	for _, num := range maxiSlice {
		if num > maxInt {
			maxInt = num
		}
	}
	return maxInt
}

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	slice := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(slice)
	elapsed := (time.Since(start)).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(slice)
	elapsed = (time.Since(start)).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
