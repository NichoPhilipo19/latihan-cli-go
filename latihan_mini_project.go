package main

import (
	"fmt"
	"math/rand"
	"time"
)

func sensorSuhu(ch chan string) {
	for {
		suhu := 20 + rand.Intn(16) // 20 - 35
		ch <- fmt.Sprintf("Suhu: %d°C", suhu)
		time.Sleep(time.Duration(rand.Intn(3)+1) * time.Second)
	}
}

func sensorKelembapan(ch chan string) {
	for {
		kelembapan := 40 + rand.Intn(41) // 40 - 80
		ch <- fmt.Sprintf("Kelembapan: %d%%", kelembapan)
		time.Sleep(time.Duration(rand.Intn(3)+1) * time.Second)
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())

	chSuhu := make(chan string)
	chKelembapan := make(chan string)

	go sensorSuhu(chSuhu)
	go sensorKelembapan(chKelembapan)

	fmt.Println("📡 Mulai membaca data sensor (Ctrl+C untuk berhenti)...")
	for {
		select {
		case dataSuhu := <-chSuhu:
			fmt.Println("[Sensor Suhu] ->", dataSuhu)
		case dataKelembapan := <-chKelembapan:
			fmt.Println("[Sensor Kelembapan] ->", dataKelembapan)
		}
	}
}
