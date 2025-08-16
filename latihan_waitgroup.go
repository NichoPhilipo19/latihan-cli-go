package main

import (
	"fmt"
	"sync"
	"time"
)

func kerja(n int, wg *sync.WaitGroup) {
	defer wg.Done() // tandai selesai
	fmt.Println("Mulai kerja", n)
	time.Sleep(1 * time.Second)
	fmt.Println("Selesai kerja", n)
}

func main() {
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go kerja(i, &wg)
	}

	wg.Wait() // tunggu semua selesai
	fmt.Println("Semua kerjaan selesai ✅")
}
