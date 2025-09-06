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
		return []int{}
	}

	elements := make([]int, size)
	for i := 0; i < size; i++ {
		elements[i] = rand.Int()
	}
	return elements
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	max := data[0]

	for _, v := range data[1:] {
		if v > max {
			max = v
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	chunkMax := make([]int, CHUNKS)

	var wg sync.WaitGroup
	wg.Add(CHUNKS)

	size := len(data) / CHUNKS
	rest := len(data) % CHUNKS
	start := 0

	for i := 0; i < CHUNKS; i++ {
		end := start + size
		if rest > 0 {
			end++
			rest--
		}
		if end > len(data) {
			end = len(data)
		}
		slice := data[start:end]
		idx := i

		go func(s []int, index int) {
			defer wg.Done()
			chunkMax[index] = maximum(s)
		}(slice, idx)

		start = end
	}

	wg.Wait()
	return maximum(chunkMax)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	numbers := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	oneStreamMax := maximum(numbers)
	elapsed := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", oneStreamMax, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	chunksSteamMax := maxChunks(numbers)
	elapsed = time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", chunksSteamMax, elapsed)
}
