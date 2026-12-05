package main

import (
	"fmt"
	"time"
)

func worker(id int) {
	for i := 0; i < 5; i++ {
		fmt.Printf("worder %d: step %d\n", id, i)
		time.Sleep(time.Second)
	}
}

func main() {

	go worker(1)
	go worker(2)
	go worker(3)

	// wait for all workers to finish
	time.Sleep(6 * time.Second)

	fmt.Println("All workers finished")

}
