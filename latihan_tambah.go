package main

import "fmt"

// Struct Produk
type Produk struct {
	Nama  string
	Harga float64
	Stok  int
}

// Method untuk menambah stok
func (p *Produk) TambahStok(jumlah int) {
	p.Stok += jumlah
	fmt.Printf("Stok %s berhasil ditambah %d. Total stok sekarang: %d\n", p.Nama, jumlah, p.Stok)
}

// Method untuk menghitung harga setelah diskon
func (p Produk) HitungDiskon(persen float64) float64 {
	// persen contoh: 10 untuk diskon 10%
	diskon := p.Harga * (persen / 100)
	return p.Harga - diskon
}

func main() {
	// Buat produk
	produk1 := Produk{"Obat Beton Kuatmax", 50000, 10}

	// Tambah stok
	produk1.TambahStok(5)

	// Hitung harga setelah diskon 20%
	hargaDiskon := produk1.HitungDiskon(20)
	fmt.Printf("Harga %s setelah diskon 20%%: Rp %.2f\n", produk1.Nama, hargaDiskon)
}
