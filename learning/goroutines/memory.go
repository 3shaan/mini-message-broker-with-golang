package main

import (
	"fmt"
	"runtime"
	"time"
)

func main() {
	const total = 10000

	for i := 0; i < total; i++ {
		go func() {
			time.Sleep(30 * time.Second)
		}()
	}

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	fmt.Println("Goroutines:", runtime.NumGoroutine())
	fmt.Printf("Heap allocated: %.2f MB\n",
		float64(m.HeapAlloc)/1024/1024)

	time.Sleep(5 * time.Second)
}
