// package latihancli

package main

import "fmt"

func main() {
	for i := 1; i <= 5; i++ {
		fmt.Println("Perulangan ke-", i)
	}

	// i := 1
	// for i <= 5 {
	// 	fmt.Println("Angka:", i)
	// 	i++
	// }

	// i := 1
	// for {
	// 	fmt.Println("Loop ke-", i)
	// 	i++
	// 	if i > 4 {
	// 		break
	// 	}
	// }

	// buah := []string{"Apel", "Jeruk", "Mangga"}

	// for index, nama := range buah {
	// 	fmt.Println(index, nama)
	// }

	// for i := 1; i <= 5; i++ {
	// 	if i == 2 {
	// 		fmt.Println("Lewati angka 2")
	// 		continue
	// 	}
	// 	if i == 4 {
	// 		fmt.Println("Stop di angka 4")
	// 		break
	// 	}
	// 	fmt.Println("Angka:", i)
	// }

	// // continue setelah break
	// data := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}

	// fmt.Println("Loop pertama:")
	// for _, v := range data {
	// 	if v == 4 {
	// 		fmt.Println("Break di angka 4")
	// 		break
	// 	}
	// 	fmt.Println(v)
	// }

	// fmt.Println("\nLoop kedua:")
	// for _, v := range data {
	// 	if v <= 4 { // mulai lagi setelah angka 4
	// 		continue
	// 	}
	// 	fmt.Println(v)
	// }

	// // Daftar umur
	// daftarUmur := []int{12, 25, 65, 17, 40, 75}

	// fmt.Println("=== Kategori Umur ===")

	// // Loop setiap umur
	// for _, umur := range daftarUmur {
	// 	if umur > 60 {
	// 		fmt.Println(umur, "→ Lansia")
	// 	} else if umur >= 18 {
	// 		fmt.Println(umur, "→ Dewasa")
	// 	} else {
	// 		fmt.Println(umur, "→ Anak-anak")
	// 	}
	// }
}
