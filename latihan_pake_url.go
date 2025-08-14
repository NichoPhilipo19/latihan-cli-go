package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
)

type DataSiswa struct {
	Index  int
	Tinggi float64
	Berat  float64
	Status string
}

func main() {
	// 1. URL CSV (ubah sesuai file kamu)
	url := "https://people.sc.fsu.edu/~jburkardt/data/csv/hw_200.csv"

	// 2. Request ke server
	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("⚠ Gagal mengakses URL:", err)
		return
	}
	defer resp.Body.Close()

	// 3. Baca CSV langsung dari stream HTTP
	reader := csv.NewReader(resp.Body)
	reader.LazyQuotes = true

	var daftarSiswa []DataSiswa
	firstLine := true
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println("⚠ Gagal membaca CSV:", err)
			return
		}

		// Lewati header
		if firstLine {
			firstLine = false
			continue
		}

		// Bersihkan data dari spasi & kutip
		indexStr := strings.TrimSpace(strings.ReplaceAll(record[0], `"`, ""))
		tinggiStr := strings.TrimSpace(strings.ReplaceAll(record[1], `"`, ""))
		beratStr := strings.TrimSpace(strings.ReplaceAll(record[2], `"`, ""))

		// Convert tipe data
		index, err := strconv.Atoi(indexStr)
		if err != nil {
			fmt.Println("⚠ Index tidak valid:", indexStr)
			continue
		}

		tinggi, err := strconv.ParseFloat(tinggiStr, 64)
		if err != nil {
			fmt.Println("⚠ Tinggi tidak valid:", tinggiStr)
			continue
		}

		berat, err := strconv.ParseFloat(beratStr, 64)
		if err != nil {
			fmt.Println("⚠ Berat tidak valid:", beratStr)
			continue
		}

		// Tentukan status berdasarkan tinggi
		status := "Pendek"
		if tinggi >= 70 {
			status = "Tinggi"
		}

		daftarSiswa = append(daftarSiswa, DataSiswa{
			Index:  index,
			Tinggi: tinggi,
			Berat:  berat,
			Status: status,
		})
	}

	// 4. Simpan hasil ke file lokal
	outputFile, err := os.Create("laporan_tinggi_berat.csv")
	if err != nil {
		fmt.Println("⚠ Gagal membuat file laporan:", err)
		return
	}
	defer outputFile.Close()

	writer := csv.NewWriter(outputFile)
	defer writer.Flush()

	// Header CSV
	writer.Write([]string{"Index", "Tinggi(Inches)", "Berat(Pounds)", "Status"})

	// Isi data ke file
	for _, siswa := range daftarSiswa {
		writer.Write([]string{
			strconv.Itoa(siswa.Index),
			fmt.Sprintf("%.2f", siswa.Tinggi),
			fmt.Sprintf("%.2f", siswa.Berat),
			siswa.Status,
		})
	}

	// 5. Tampilkan tabel ke terminal
	fmt.Println("\n📊 Data Tinggi & Berat:")
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', tabwriter.Debug)
	fmt.Fprintf(tw, "Index\tTinggi(Inches)\tBerat(Pounds)\tStatus\n")
	for _, siswa := range daftarSiswa {
		fmt.Fprintf(tw, "%d\t%.2f\t%.2f\t%s\n",
			siswa.Index,
			siswa.Tinggi,
			siswa.Berat,
			siswa.Status)
	}
	tw.Flush()

	fmt.Println("\n✅ Laporan berhasil disimpan ke laporan_tinggi_berat.csv")
}
