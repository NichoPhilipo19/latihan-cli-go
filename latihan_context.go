package main

import (
	"context"
	"fmt"
	"time"
)

func kerja(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			fmt.Println("⛔ Pekerjaan dihentikan:", ctx.Err())
			return
		default:
			fmt.Println("⏳ Lagi kerja...")
			time.Sleep(500 * time.Millisecond)
		}
	}
}

func main() {
	// buat context dengan timeout 2 detik
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	go kerja(ctx)

	time.Sleep(3 * time.Second)
	fmt.Println("Program selesai")
}
