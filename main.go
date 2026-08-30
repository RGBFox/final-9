package main

import (
	"fmt"
	"math"
	"math/rand"
	"time"

	"sync"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	//структура со всеми необходимыми данными
	var stru struct {
		slic []int
		mu   sync.Mutex
		wg   sync.WaitGroup
	}
	stru.slic = make([]int, 0, size)

	//разделяем работу по нескольким ядрам
	each := float64(size) / float64(CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		stru.wg.Add(1)
		go func(i int) {
			defer stru.wg.Done()
			sli := make([]int, 0, size/(CHUNKS-1))

			for a := i * int(math.Floor(each)); a < (i+1)*int(math.Floor(each)); a++ {
				r := rand.Int()
				sli = append(sli, r)
			}
			stru.mu.Lock()
			stru.slic = append(stru.slic, sli...)
			stru.mu.Unlock()

			//добираем остатки (не оптимизированный участок, но ввиду небольшого размера можно пренебречь)
			if i == CHUNKS-1 {
				for b := 1; b <= size%CHUNKS; b++ {
					r := rand.Int()
					stru.mu.Lock()
					stru.slic = append(stru.slic, r)
					stru.mu.Unlock()
				}
			}
		}(i)
	}

	stru.wg.Wait()
	return stru.slic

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
	//структура с данными синхронизации
	var stru struct {
		res int
		mu  sync.RWMutex
		wg  sync.WaitGroup
	}

	//разделяем работу по нескольким ядрам
	each := float64(len(data)) / float64(CHUNKS)
	if len(data) != 0 {
		stru.res = data[0]
	} else {
		return 0
	}
	//нет смысла в многопоточности при малом количестве элементов
	if (len(data)) <= CHUNKS {
		var res int
		for _, b := range data {
			if b > res {
				res = b
			}
		}
		return res

	}
	for i := 0; i < CHUNKS; i++ {
		stru.wg.Add(1)
		go func(i int) {
			defer stru.wg.Done()
			// создаем локальную переменную для каждого среза
			res := data[0]
			for a := i * int(math.Floor(each)); a < (i+1)*int(math.Floor(each)); a++ {
				now := data[a]
				if now > res {
					res = data[a]
				}

			}

			if i == CHUNKS-1 {
				num := (i * int(math.Floor(each)))
				for b := 0; b < len(data)%CHUNKS; b++ {
					if data[b+num] > res {
						res = data[b+num]
					}
				}
			}

			stru.mu.RLock()
			if res > stru.res {
				stru.mu.RUnlock()
				stru.mu.Lock()
				//повторная проверка если вдруг число изменилось
				if res > stru.res {
					stru.res = res
					stru.mu.Unlock()
				} else {
					stru.mu.Unlock()
				}
			} else {
				stru.mu.RUnlock()
			}
		}(i)
	}

	stru.wg.Wait()
	return stru.res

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
