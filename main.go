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
	slic := make([]int, 0, size)
	for a := 0; a < size; a++ {
		r := rand.Int()
		slic = append(slic, r)
	}
	return slic
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	var res int
	if len(data) != 0 {
		res = data[0]
	} else {
		return 0
	}
	for _, b := range data {
		if b > res {
			res = b
		}
	}
	return res
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	var wg sync.WaitGroup

	//нет смысла в многопоточности при малом количестве элементов
	if (len(data)) <= CHUNKS {
		return maximum(data)
	}

	//разделяем работу по нескольким ядрам
	each := len(data) / CHUNKS
	//слайс для вписывания максимума
	result := make([]int, CHUNKS)
	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			//создаем локальную переменную для каждого среза
			start := i * each
			end := (i + 1) * each
			//последний участок собирает все данные
			if i == CHUNKS-1 {
				end = len(data)
			}

			res := maximum(data[start:end])

			result[i] = res

		}(i)
	}

	wg.Wait()
	return maximum(result)

}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	numbers := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(numbers)
	elapsed := time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Milliseconds())

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(numbers)
	elapsed = time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Milliseconds())
}
