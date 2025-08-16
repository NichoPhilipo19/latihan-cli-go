package main

import "fmt"

// Struct Produk
type Produk struct {
	Nama  string
	Harga int
	Stok  int
}

// Method: cek stok tersedia atau tidak
func (p *Produk) CekStok(qty int) bool {
	return p.Stok >= qty
}

// Method: proses pembelian
func (p *Produk) Beli(qty int) (int, string) {
	if p.CekStok(qty) {
		total := p.Harga * qty
		p.Stok -= qty // stok berkurang
		return total, "✅ Pembelian berhasil"
	}
	return 0, "❌ Stok tidak cukup"
}

func main() {
	// Daftar produk
	produk1 := Produk{"Obat Beton Kuatmax", 50000, 20}
	produk2 := Produk{"Semen Instan", 75000, 5}

	// Pesan 10 unit produk1
	fmt.Println("Pesan:", produk1.Nama, "- 10 unit")
	total, msg := produk1.Beli(10)
	fmt.Println(msg)
	fmt.Println("Total harga:", total)
	fmt.Println("Sisa stok:", produk1.Stok)

	// Pesan 7 unit produk2
	fmt.Println("\nPesan:", produk2.Nama, "- 7 unit")
	total, msg = produk2.Beli(7)
	fmt.Println(msg)
	fmt.Println("Total harga:", total)
	fmt.Println("Sisa stok:", produk2.Stok)

	// Pesan lagi produk1 setelah stok berkurang
	fmt.Println("\nPesan:", produk1.Nama, "- 15 unit")
	total, msg = produk1.Beli(15)
	fmt.Println(msg)
	fmt.Println("Total harga:", total)
	fmt.Println("Sisa stok:", produk1.Stok)
}
