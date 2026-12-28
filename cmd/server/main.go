// Command server menjalankan website FIFA 23 LCS Analyzer.
//
//	go run ./cmd/server
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"fifa23-lcs-analyzer/internal/tubes"
)

// main membaca pengaturan, memuat dataset, lalu menjalankan web server.
func main() {
	alamat := flag.String("addr", ":8080", "alamat HTTP server")
	lokasiData := flag.String("data", "dataset/raw/FIFA23_official_data.csv", "path file CSV FIFA 23")
	folderWeb := flag.String("web", ".", "folder yang berisi templates/ dan static/")
	maksPopulasi := flag.Int("max-population", 5000, "batas ukuran populasi untuk perbandingan ranking (seluruh 17660 pemain butuh ±1,3 GB RAM)")
	maksBenchmark := flag.Int("max-benchmark", 10000, "batas ukuran input per titik benchmark via website (n = 10000 butuh ±400 MB per tabel DP)")
	maksDP := flag.Int("max-dp", 15, "jumlah pemain maksimal yang digambar di tabel DP (populasi lebih besar ditampilkan sebagai cuplikan)")
	trialPembanding := flag.Int("baseline-trials", tubes.TrialPembandingDefault,
		"jumlah permutasi acak pembanding LCS (dikurangi otomatis untuk N besar, minimal 5)")
	flag.Parse()

	port := os.Getenv("PORT")
	if port != "" && *alamat == ":8080" {
		*alamat = ":" + port
	}

	batas := tubes.Batas{
		MaksPopulasi:        *maksPopulasi,
		MaksUkuranBenchmark: *maksBenchmark,
		MaksJumlahUkuran:    12,
		MaksPengulangan:     20,
		MaksDP:              *maksDP,
		TrialPembanding:     *trialPembanding,
	}

	mulai := time.Now()
	dataset, pesanGagalMuat := tubes.MuatDatasetDariFile(*lokasiData)
	if pesanGagalMuat != "" {
		log.Printf("PERINGATAN: dataset gagal dimuat: %s", pesanGagalMuat)
	} else {
		r := tubes.HitungRingkasan(dataset)
		log.Printf("dataset %s dimuat dalam %v: %d baris, %d pemain valid, %d ditolak, %d peringatan",
			r.NamaFile, time.Since(mulai).Round(time.Millisecond), r.BarisDibaca, r.JumlahPemain, r.JumlahDitolak, r.JumlahPeringatan)
	}

	pesanGagal := tubes.SiapkanServer(dataset, pesanGagalMuat, batas, *folderWeb)
	if pesanGagal != "" {
		log.Fatal(pesanGagal)
	}
	server := &http.Server{
		Addr:              *alamat,
		Handler:           tubes.DaftarRute(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      10 * time.Minute,
	}
	log.Printf("FIFA 23 LCS Analyzer berjalan di http://localhost%s", *alamat)
	log.Fatal(server.ListenAndServe())
}
