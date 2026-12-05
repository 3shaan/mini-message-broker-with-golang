package main

import (
	"fmt"
	"runtime"
	"sync"
)

func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done()

	fmt.Printf("worker %d starting\n", id)

	// simulate work
	for i := 0; i < 1000000000; i++ {
	}

	fmt.Printf("worker %d done\n", id)
}

func main() {
	runtime.GOMAXPROCS(2)

	fmt.Println("Available logical cpus", runtime.NumCPU())
	fmt.Println("GO max procs", runtime.GOMAXPROCS(0))

	var wg sync.WaitGroup

	for i := 1; i <= 10; i++ {
		wg.Add(1)
		go worker(i, &wg)
	}

	wg.Wait()

	fmt.Println("all worker completed")

}
