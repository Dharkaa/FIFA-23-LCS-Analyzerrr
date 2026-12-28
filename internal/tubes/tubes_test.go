package tubes

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// lokasiDatasetAsli adalah lokasi file dataset FIFA 23 asli.
const lokasiDatasetAsli = "../../dataset/raw/FIFA23_official_data.csv"

// adaFile memeriksa apakah sebuah file ada.
func adaFile(lokasi string) bool {
	file, gagal := os.Open(lokasi)
	if gagal != nil {
		return false
	}
	file.Close()
	return true
}

// ==================== TEST: PEMBACAAN DATASET ====================

const headerUji = "ID,Name,Age,Overall,Potential,Club,Position\n"

// TestMuatDatasetValid menguji pembacaan CSV yang valid.
func TestMuatDatasetValid(t *testing.T) {
	isiCSV := headerUji +
		`2,Player B,25,80,85,Club X,"<span class=""pos pos28"">SUB"` + "\n" +
		`1,Player A,30,90,90,nan,nan` + "\n"
	ds, pesanGagal := MuatDatasetDariTeks(strings.NewReader(isiCSV))
	if pesanGagal != "" {
		t.Fatal(pesanGagal)
	}
	if len(ds.DaftarPemain) != 2 || ds.BarisDibaca != 2 || len(ds.Ditolak) != 0 {
		t.Fatalf("hasil tidak sesuai: pemain=%d baris=%d ditolak=%v", len(ds.DaftarPemain), ds.BarisDibaca, ds.Ditolak)
	}
	if ds.DaftarPemain[0].ID != 1 {
		t.Errorf("pemain harus diurutkan berdasarkan ID, dapat %d", ds.DaftarPemain[0].ID)
	}
	if ds.DaftarPemain[1].Posisi != "SUB" {
		t.Errorf("posisi tidak dirapikan: %q", ds.DaftarPemain[1].Posisi)
	}
	if ds.DaftarPemain[0].Klub != "" || ds.DaftarPemain[0].Posisi != "" {
		t.Errorf("nilai 'nan' harus menjadi kosong: %+v", ds.DaftarPemain[0])
	}
	ringkasan := HitungRingkasan(ds)
	if !ringkasan.Valid || ringkasan.JumlahIDUnik != 2 || ringkasan.OverallMaks != 90 {
		t.Errorf("ringkasan salah: %+v", ringkasan)
	}
}

// TestMuatDatasetDenganBOM menguji pembacaan CSV yang diawali BOM.
func TestMuatDatasetDenganBOM(t *testing.T) {
	isiCSV := "\ufeffID,Name,Overall,Potential\n1,A,70,75\n"
	ds, pesanGagal := MuatDatasetDariTeks(strings.NewReader(isiCSV))
	if pesanGagal != "" {
		t.Fatal(pesanGagal)
	}
	if !ds.AdaBOM || len(ds.DaftarPemain) != 1 {
		t.Fatalf("BOM tidak ditangani: bom=%v pemain=%d", ds.AdaBOM, len(ds.DaftarPemain))
	}
}

// TestMuatDatasetKolomHilang menguji penolakan CSV yang kehilangan kolom wajib.
func TestMuatDatasetKolomHilang(t *testing.T) {
	ds, pesanGagal := MuatDatasetDariTeks(strings.NewReader("ID,Name,Overall\n1,A,70\n"))
	if ds != nil || !strings.Contains(pesanGagal, "Potential") {
		t.Fatalf("harus gagal karena kolom Potential hilang, pesan=%q", pesanGagal)
	}
}

// TestMuatDatasetFileKosong menguji penolakan file CSV kosong.
func TestMuatDatasetFileKosong(t *testing.T) {
	ds, pesanGagal := MuatDatasetDariTeks(strings.NewReader(""))
	if ds != nil || pesanGagal == "" {
		t.Fatal("file kosong harus gagal")
	}
}

// TestMuatDatasetIDDuplikat menguji penolakan baris dengan ID duplikat.
func TestMuatDatasetIDDuplikat(t *testing.T) {
	isiCSV := "ID,Name,Overall,Potential\n1,A,70,75\n1,B,71,76\n2,C,60,60\n"
	ds, pesanGagal := MuatDatasetDariTeks(strings.NewReader(isiCSV))
	if pesanGagal != "" {
		t.Fatal(pesanGagal)
	}
	if len(ds.DaftarPemain) != 1 || ds.DaftarPemain[0].ID != 2 {
		t.Fatalf("ID duplikat tidak boleh dipilih diam-diam: %+v", ds.DaftarPemain)
	}
	if len(ds.Ditolak) != 2 || len(ds.IDDuplikat) != 1 || ds.IDDuplikat[0] != 1 {
		t.Fatalf("duplikasi tidak dilaporkan: ditolak=%v duplikat=%v", ds.Ditolak, ds.IDDuplikat)
	}
	if HitungRingkasan(ds).Valid {
		t.Error("dataset dengan baris ditolak tidak boleh berstatus valid penuh")
	}
}

// TestMuatDatasetBarisTidakValid menguji pencatatan baris CSV yang tidak valid.
func TestMuatDatasetBarisTidakValid(t *testing.T) {
	isiCSV := "ID,Name,Overall,Potential\n" +
		",A,70,75\n" + // ID kosong
		"x,B,70,75\n" + // ID bukan angka
		"3,,70,75\n" + // Name kosong
		"4,D,abc,75\n" + // Overall bukan angka
		"5,E,70,150\n" + // Potential di luar rentang
		"6,F,70\n" + // jumlah kolom salah
		"7,G,70,75\n"
	ds, pesanGagal := MuatDatasetDariTeks(strings.NewReader(isiCSV))
	if pesanGagal != "" {
		t.Fatal(pesanGagal)
	}
	if len(ds.DaftarPemain) != 1 || len(ds.Ditolak) != 6 || ds.BarisDibaca != 7 {
		t.Fatalf("pemain=%d ditolak=%d baris=%d: %v", len(ds.DaftarPemain), len(ds.Ditolak), ds.BarisDibaca, ds.Ditolak)
	}
	for i := 0; i < len(ds.Ditolak); i++ {
		if ds.Ditolak[i].Baris < 2 || ds.Ditolak[i].Alasan == "" {
			t.Errorf("baris ditolak harus punya nomor baris dan alasan: %+v", ds.Ditolak[i])
		}
	}
	if ds.Ditolak[0].Baris != 2 {
		t.Errorf("nomor baris pertama seharusnya 2, dapat %d", ds.Ditolak[0].Baris)
	}
}

// TestRapikanPosisi menguji pembersihan nilai kolom Position.
func TestRapikanPosisi(t *testing.T) {
	daftarKasus := [][2]string{
		{`<span class="pos pos28">SUB`, "SUB"},
		{"ST", "ST"},
		{" nan ", ""},
		{"lcb", "LCB"},
	}
	for i := 0; i < len(daftarKasus); i++ {
		masukan := daftarKasus[i][0]
		harapan := daftarKasus[i][1]
		hasil := rapikanPosisi(masukan)
		if hasil != harapan {
			t.Errorf("rapikanPosisi(%q) = %q, seharusnya %q", masukan, hasil, harapan)
		}
	}
}

// TestUbahKeAngka menguji konversi teks ke bilangan bulat.
func TestUbahKeAngka(t *testing.T) {
	daftarBenar := map[string]int{"0": 0, "42": 42, "+7": 7, "-15": -15, "9223372036854775807": 9223372036854775807}
	for teks := range daftarBenar {
		nilai, berhasil := ubahKeAngka(teks)
		if !berhasil || nilai != daftarBenar[teks] {
			t.Errorf("ubahKeAngka(%q) = %d, %v; seharusnya %d", teks, nilai, berhasil, daftarBenar[teks])
		}
	}
	daftarSalah := []string{"", "+", "-", "abc", "1.5", "12a", " 3", "9223372036854775808"}
	for i := 0; i < len(daftarSalah); i++ {
		nilai, berhasil := ubahKeAngka(daftarSalah[i])
		if berhasil {
			t.Errorf("ubahKeAngka(%q) seharusnya gagal, dapat %d", daftarSalah[i], nilai)
		}
	}
}

// TestMuatDatasetAsli menguji pembacaan file dataset FIFA 23 asli.
func TestMuatDatasetAsli(t *testing.T) {
	if !adaFile(lokasiDatasetAsli) {
		t.Skip("dataset tidak ditemukan:", lokasiDatasetAsli)
	}
	ds, pesanGagal := MuatDatasetDariFile(lokasiDatasetAsli)
	if pesanGagal != "" {
		t.Fatal(pesanGagal)
	}
	r := HitungRingkasan(ds)
	t.Logf("baris=%d valid=%d unik=%d ditolak=%d peringatan=%d overall=%d–%d potential=%d–%d",
		r.BarisDibaca, r.JumlahPemain, r.JumlahIDUnik, r.JumlahDitolak, r.JumlahPeringatan,
		r.OverallMin, r.OverallMaks, r.PotentialMin, r.PotentialMaks)
	if r.JumlahPemain == 0 || r.JumlahIDUnik != r.JumlahPemain {
		t.Fatalf("dataset tidak konsisten: %+v", r)
	}
}

// ==================== TEST: SORTING MANUAL ====================

// TestMergeSortSamaDenganInsertionSort menguji hasil merge sort sama dengan insertion sort.
func TestMergeSortSamaDenganInsertionSort(t *testing.T) {
	pengacak := rand.New(rand.NewSource(9))
	for trial := 0; trial < 200; trial++ {
		daftar := make([]int, pengacak.Intn(60))
		for i := 0; i < len(daftar); i++ {
			daftar[i] = pengacak.Intn(20) - 5
		}
		harapan := salinDaftarAngka(daftar)
		insertionSortInt(harapan)
		hasil := urutkanAngka(daftar)
		if !samaPersis(hasil, harapan) {
			t.Fatalf("merge sort %v ≠ insertion sort %v", hasil, harapan)
		}
	}
}

// TestMergeSortStabil menguji merge sort bersifat stabil.
func TestMergeSortStabil(t *testing.T) {
	daftar := []MasalahBaris{{Baris: 5, ID: "a"}, {Baris: 2, ID: "b"}, {Baris: 5, ID: "c"}, {Baris: 2, ID: "d"}}
	hasil := urutkanMasalahBerdasarkanBaris(daftar)
	urutanID := ""
	for i := 0; i < len(hasil); i++ {
		urutanID += hasil[i].ID
	}
	if urutanID != "bdac" {
		t.Fatalf("merge sort tidak stabil: %s", urutanID)
	}
}

// ==================== TEST: POPULASI ====================

// buatPemainUji membuat n pemain buatan untuk pengujian.
func buatPemainUji(n int) []Pemain {
	daftar := make([]Pemain, n)
	for i := 0; i < n; i++ {
		posisi := "ST"
		if i%2 == 0 {
			posisi = "GK"
		}
		daftar[i] = Pemain{ID: i + 1, Nama: "P", Overall: 50 + i%40, Potential: 60 + i%35, Posisi: posisi, Klub: "Club", Usia: 18 + i%20}
	}
	return daftar
}

// teks membuat pointer string untuk nilai filter.
func teks(nilai string) *string { return &nilai }

// angka membuat pointer int untuk nilai filter.
func angka(nilai int) *int { return &nilai }

// TestPopulasiSemuaValid menguji pembentukan populasi mode semua pemain valid.
func TestPopulasiSemuaValid(t *testing.T) {
	populasi, pesanGagal := bentukPopulasi(buatPemainUji(10), KonfigurasiPopulasi{Mode: modeSemuaValid}, 0)
	if pesanGagal != "" || populasi.Ukuran != 10 {
		t.Fatalf("populasi=%v pesan=%q", populasi, pesanGagal)
	}
}

// TestFilterDiterapkanSebelumRanking menguji filter posisi pada pembentukan populasi.
func TestFilterDiterapkanSebelumRanking(t *testing.T) {
	konfigurasi := KonfigurasiPopulasi{Mode: modeSemuaValid, Filter: FilterPopulasi{Posisi: teks("gk")}}
	populasi, pesanGagal := bentukPopulasi(buatPemainUji(10), konfigurasi, 0)
	if pesanGagal != "" {
		t.Fatal(pesanGagal)
	}
	if populasi.Ukuran != 5 {
		t.Fatalf("filter posisi GK harus menghasilkan 5 pemain, dapat %d", populasi.Ukuran)
	}
	for i := 0; i < len(populasi.DaftarPemain); i++ {
		if populasi.DaftarPemain[i].Posisi != "GK" {
			t.Fatalf("pemain non-GK lolos filter: %+v", populasi.DaftarPemain[i])
		}
	}
}

// TestFilterUsia menguji filter rentang usia pada pembentukan populasi.
func TestFilterUsia(t *testing.T) {
	daftar := buatPemainUji(40)
	daftar[0].Usia = 0
	konfigurasi := KonfigurasiPopulasi{Filter: FilterPopulasi{UsiaMin: angka(18), UsiaMaks: angka(20)}}
	populasi, pesanGagal := bentukPopulasi(daftar, konfigurasi, 0)
	if pesanGagal != "" {
		t.Fatal(pesanGagal)
	}
	for i := 0; i < len(populasi.DaftarPemain); i++ {
		usia := populasi.DaftarPemain[i].Usia
		if usia < 18 || usia > 20 {
			t.Fatalf("usia di luar filter: %+v", populasi.DaftarPemain[i])
		}
	}
}

// TestSamplingDeterministik menguji sampling populasi yang deterministik berdasarkan seed.
func TestSamplingDeterministik(t *testing.T) {
	daftar := buatPemainUji(500)
	a, pesanGagal := bentukPopulasi(daftar, KonfigurasiPopulasi{Mode: modeSampel, UkuranSampel: 50, Seed: 42}, 0)
	if pesanGagal != "" {
		t.Fatal(pesanGagal)
	}
	b, pesanB := bentukPopulasi(daftar, KonfigurasiPopulasi{Mode: modeSampel, UkuranSampel: 50, Seed: 42}, 0)
	c, pesanC := bentukPopulasi(daftar, KonfigurasiPopulasi{Mode: modeSampel, UkuranSampel: 50, Seed: 7}, 0)
	if pesanB != "" || pesanC != "" {
		t.Fatal(pesanB, pesanC)
	}
	if !samaPersis(ambilDaftarID(a.DaftarPemain), ambilDaftarID(b.DaftarPemain)) {
		t.Fatal("seed sama harus menghasilkan anggota sampel yang sama")
	}
	if samaPersis(ambilDaftarID(a.DaftarPemain), ambilDaftarID(c.DaftarPemain)) {
		t.Fatal("seed berbeda seharusnya menghasilkan sampel berbeda")
	}
	sudahAda := make(map[int]bool)
	for i := 0; i < len(a.DaftarPemain); i++ {
		id := a.DaftarPemain[i].ID
		if sudahAda[id] {
			t.Fatal("ID duplikat dalam sampel")
		}
		sudahAda[id] = true
		if i > 0 && a.DaftarPemain[i-1].ID >= id {
			t.Fatal("sampel harus diurutkan berdasarkan ID")
		}
	}
}

// TestPopulasiInputSalah menguji penolakan konfigurasi populasi yang salah.
func TestPopulasiInputSalah(t *testing.T) {
	daftar := buatPemainUji(20)
	daftarKasus := []KonfigurasiPopulasi{
		{Mode: "top_n"},
		{Mode: modeSampel, UkuranSampel: 0},
		{Mode: modeSampel, UkuranSampel: -5},
		{Mode: modeSampel, UkuranSampel: 21},
		{Mode: modeSampel, UkuranSampel: 15},
		{Mode: modeSemuaValid},
		{Filter: FilterPopulasi{Klub: teks("Tidak Ada")}},
		{Filter: FilterPopulasi{UsiaMin: angka(30), UsiaMaks: angka(20)}},
	}
	for i := 0; i < len(daftarKasus); i++ {
		populasi, pesanGagal := bentukPopulasi(daftar, daftarKasus[i], 10)
		if populasi != nil || pesanGagal == "" {
			t.Errorf("kasus %d (%+v) harus ditolak", i, daftarKasus[i])
		}
	}
}

// ==================== TEST: RANKING ====================

// contohREADME adalah data contoh pemain dari README.
var contohREADME = []Pemain{
	{ID: 101, Nama: "Player A", Overall: 91, Potential: 95},
	{ID: 102, Nama: "Player B", Overall: 89, Potential: 90},
	{ID: 103, Nama: "Player C", Overall: 87, Potential: 93},
	{ID: 104, Nama: "Player D", Overall: 85, Potential: 88},
	{ID: 105, Nama: "Player E", Overall: 83, Potential: 91},
}

// TestRankingContohREADME menguji ranking Overall dan Potential pada contoh README.
func TestRankingContohREADME(t *testing.T) {
	pasangan, pesanGagal := bentukRanking(contohREADME, tieBreakUtama)
	if pesanGagal != "" {
		t.Fatal(pesanGagal)
	}
	harapanX := []int{101, 102, 103, 104, 105}
	if !samaPersis(pasangan.X, harapanX) {
		t.Errorf("ranking Overall = %v, seharusnya %v", pasangan.X, harapanX)
	}
	harapanY := []int{101, 103, 105, 102, 104}
	if !samaPersis(pasangan.Y, harapanY) {
		t.Errorf("ranking Potential = %v, seharusnya %v", pasangan.Y, harapanY)
	}
}

// TestTieBreakIDAscending menguji aturan tie-breaker utama dan alternatif.
func TestTieBreakIDAscending(t *testing.T) {
	populasi := []Pemain{
		{ID: 30, Overall: 80, Potential: 70},
		{ID: 10, Overall: 80, Potential: 70},
		{ID: 20, Overall: 90, Potential: 70},
	}
	hasilOverall := ambilDaftarID(urutkanRanking(populasi, true, tieBreakUtama))
	if !samaPersis(hasilOverall, []int{20, 10, 30}) {
		t.Errorf("tie-break Overall salah: %v", hasilOverall)
	}
	hasilPotential := ambilDaftarID(urutkanRanking(populasi, false, tieBreakUtama))
	if !samaPersis(hasilPotential, []int{10, 20, 30}) {
		t.Errorf("tie-break Potential salah: %v", hasilPotential)
	}
	hasilAlternatif := ambilDaftarID(urutkanRanking(populasi, true, tieBreakAlternatif))
	if !samaPersis(hasilAlternatif, []int{20, 30, 10}) {
		t.Errorf("tie-break alternatif salah: %v", hasilAlternatif)
	}
}

// TestRankingDescendingDanTidakMengubahAsli menguji ranking descending tanpa mengubah populasi asli.
func TestRankingDescendingDanTidakMengubahAsli(t *testing.T) {
	populasi := make([]Pemain, len(contohREADME))
	copy(populasi, contohREADME)
	rankingOverall := urutkanRanking(populasi, true, tieBreakUtama)
	for i := 1; i < len(rankingOverall); i++ {
		if rankingOverall[i-1].Overall < rankingOverall[i].Overall {
			t.Fatal("ranking Overall tidak descending")
		}
	}
	rankingPotential := urutkanRanking(populasi, false, tieBreakUtama)
	for i := 1; i < len(rankingPotential); i++ {
		if rankingPotential[i-1].Potential < rankingPotential[i].Potential {
			t.Fatal("ranking Potential tidak descending")
		}
	}
	if !samaPersis(ambilDaftarID(populasi), ambilDaftarID(contohREADME)) {
		t.Fatal("sorting tidak boleh mengubah populasi asli")
	}
}

// TestCekInvariant menguji pemeriksaan invariant dua sequence ranking.
func TestCekInvariant(t *testing.T) {
	pesan := cekInvariant([]int{1, 2, 3}, []int{3, 1, 2})
	if pesan != "" {
		t.Errorf("permutasi valid ditolak: %s", pesan)
	}
	daftarSalah := [][2][]int{
		{{1, 2}, {1, 2, 3}},
		{{1, 1, 2}, {1, 2, 2}},
		{{1, 2, 3}, {1, 2, 4}},
	}
	for i := 0; i < len(daftarSalah); i++ {
		if cekInvariant(daftarSalah[i][0], daftarSalah[i][1]) == "" {
			t.Errorf("invariant harus gagal untuk %v", daftarSalah[i])
		}
	}
}

// ==================== TEST: LCS ====================

// kasusLCS adalah satu kasus uji LCS beserta panjang yang diharapkan.
type kasusLCS struct {
	nama    string
	x, y    []int
	harapan int
}

var daftarKasusLCS = []kasusLCS{
	{"kosong", nil, nil, 0},
	{"satu kosong", []int{1, 2}, nil, 0},
	{"identik", []int{1, 2, 3, 4}, []int{1, 2, 3, 4}, 4},
	{"tidak ada yang sama", []int{1, 2, 3}, []int{4, 5, 6}, 0},
	{"terbalik", []int{1, 2, 3, 4}, []int{4, 3, 2, 1}, 1},
	{"satu elemen sama", []int{7}, []int{7}, 1},
	{"satu elemen beda", []int{7}, []int{8}, 0},
	{"contoh README", []int{101, 102, 103, 104, 105}, []int{101, 103, 105, 102, 104}, 3},
	{"beberapa LCS", []int{1, 2, 3, 4}, []int{2, 1, 4, 3}, 2},
	{"elemen berulang", []int{1, 3, 4, 1, 2, 1, 3}, []int{3, 4, 1, 2, 1, 3}, 6},
	{"klasik ABCBDAB/BDCABA", []int{'A', 'B', 'C', 'B', 'D', 'A', 'B'}, []int{'B', 'D', 'C', 'A', 'B', 'A'}, 4},
}

// fixtureWajib adalah kasus uji LCS wajib dengan panjang yang sudah diketahui.
var fixtureWajib = []kasusLCS{
	{"identik [1,2,3]", []int{1, 2, 3}, []int{1, 2, 3}, 3},
	{"terbalik [1,2,3]/[3,2,1]", []int{1, 2, 3}, []int{3, 2, 1}, 1},
	{"[1,2,3,4]/[1,3,4]", []int{1, 2, 3, 4}, []int{1, 3, 4}, 3},
	{"[1,2,4,3]/[1,3,4]", []int{1, 2, 4, 3}, []int{1, 3, 4}, 2},
	{"X kosong", []int{}, []int{1, 2}, 0},
	{"Y kosong", []int{1, 2}, []int{}, 0},
	{"keduanya kosong", []int{}, []int{}, 0},
}

// periksaLCS memeriksa hasil kedua algoritma LCS untuk satu kasus uji.
func periksaLCS(t *testing.T, nama string, x, y []int, harapan int) {
	t.Helper()
	iteratif := lcsIteratif(x, y)
	rekursif := lcsRekursif(x, y)
	if iteratif.Panjang != harapan || rekursif.Panjang != harapan {
		t.Errorf("%s: panjang iteratif=%d rekursif=%d, seharusnya %d", nama, iteratif.Panjang, rekursif.Panjang, harapan)
	}
	alasan := validasiLCS(iteratif, x, y)
	if alasan != "" {
		t.Errorf("%s: hasil iteratif tidak valid: %s", nama, alasan)
	}
	alasan = validasiLCS(rekursif, x, y)
	if alasan != "" {
		t.Errorf("%s: hasil rekursif tidak valid: %s", nama, alasan)
	}
	if !samaPersis(iteratif.Urutan, rekursif.Urutan) {
		t.Errorf("%s: sequence berbeda: iteratif=%v rekursif=%v", nama, iteratif.Urutan, rekursif.Urutan)
	}
}

// lcsBruteForce menghitung panjang LCS tanpa memo sebagai pembanding hasil.
func lcsBruteForce(x, y []int) int {
	if len(x) == 0 || len(y) == 0 {
		return 0
	}
	if x[len(x)-1] == y[len(y)-1] {
		return 1 + lcsBruteForce(x[:len(x)-1], y[:len(y)-1])
	}
	a := lcsBruteForce(x[:len(x)-1], y)
	b := lcsBruteForce(x, y[:len(y)-1])
	if a > b {
		return a
	}
	return b
}

// TestFixtureWajib menguji kedua algoritma LCS pada fixture wajib.
func TestFixtureWajib(t *testing.T) {
	for i := 0; i < len(fixtureWajib); i++ {
		kasus := fixtureWajib[i]
		periksaLCS(t, kasus.nama, kasus.x, kasus.y, kasus.harapan)
	}
}

// TestKasusLCS menguji kedua algoritma LCS pada kumpulan kasus umum.
func TestKasusLCS(t *testing.T) {
	for i := 0; i < len(daftarKasusLCS); i++ {
		kasus := daftarKasusLCS[i]
		periksaLCS(t, kasus.nama, kasus.x, kasus.y, kasus.harapan)
	}
}

// TestPermutasiAcak menguji kedua algoritma LCS pada permutasi acak terhadap brute force.
func TestPermutasiAcak(t *testing.T) {
	pengacak := rand.New(rand.NewSource(1))
	for trial := 0; trial < 200; trial++ {
		n := pengacak.Intn(9) + 1
		x := pengacak.Perm(n)
		y := pengacak.Perm(n)
		periksaLCS(t, "permutasi", x, y, lcsBruteForce(x, y))
	}
}

// TestAcakDenganElemenBerulang menguji kedua algoritma LCS pada sequence dengan elemen berulang.
func TestAcakDenganElemenBerulang(t *testing.T) {
	pengacak := rand.New(rand.NewSource(2))
	for trial := 0; trial < 200; trial++ {
		x := make([]int, pengacak.Intn(9))
		y := make([]int, pengacak.Intn(9))
		for i := 0; i < len(x); i++ {
			x[i] = pengacak.Intn(4)
		}
		for i := 0; i < len(y); i++ {
			y[i] = pengacak.Intn(4)
		}
		periksaLCS(t, "berulang", x, y, lcsBruteForce(x, y))
	}
}

// TestPermutasiRankingBesar menguji kedua algoritma LCS pada permutasi berukuran besar.
func TestPermutasiRankingBesar(t *testing.T) {
	pengacak := rand.New(rand.NewSource(3))
	n := 1500
	x := pengacak.Perm(n)
	y := salinDaftarAngka(x)
	for k := 0; k < 100; k++ {
		i := pengacak.Intn(n)
		j := pengacak.Intn(n)
		y[i], y[j] = y[j], y[i]
	}
	iteratif := lcsIteratif(x, y)
	rekursif := lcsRekursif(x, y)
	if iteratif.Panjang != rekursif.Panjang {
		t.Fatalf("panjang berbeda: %d vs %d", iteratif.Panjang, rekursif.Panjang)
	}
	alasan := validasiLCS(rekursif, x, y)
	if alasan != "" {
		t.Fatal(alasan)
	}
}

// TestPenandaMemo menguji penanda state memo pada LCS rekursif.
func TestPenandaMemo(t *testing.T) {
	x := []int{1, 2, 3}
	y := []int{4, 5, 6}
	memo := lcsRekursifMemo(x, y)
	if nilaiSel(memo, 3, 3) != 0 {
		t.Fatalf("nilai 0 yang sah harus tersimpan, dapat %d", nilaiSel(memo, 3, 3))
	}
	if hitungSelTerhitung(memo) == 0 {
		t.Fatal("sel memo yang dihitung harus tercatat")
	}
}

// TestAdalahSubsequence menguji pemeriksaan subsequence.
func TestAdalahSubsequence(t *testing.T) {
	if !adalahSubsequence([]int{1, 3}, []int{1, 2, 3}) || adalahSubsequence([]int{3, 1}, []int{1, 2, 3}) {
		t.Fatal("adalahSubsequence salah")
	}
	if !adalahSubsequence(nil, []int{1}) {
		t.Fatal("sequence kosong adalah subsequence dari apa pun")
	}
}

// TestPanjangLCSSamaDenganIteratif menguji panjangLCS menghasilkan panjang yang sama dengan lcsIteratif.
func TestPanjangLCSSamaDenganIteratif(t *testing.T) {
	pengacak := rand.New(rand.NewSource(5))
	for trial := 0; trial < 200; trial++ {
		x := make([]int, pengacak.Intn(12))
		y := make([]int, pengacak.Intn(12))
		for i := 0; i < len(x); i++ {
			x[i] = pengacak.Intn(5)
		}
		for i := 0; i < len(y); i++ {
			y[i] = pengacak.Intn(5)
		}
		hasil := panjangLCS(x, y)
		harapan := lcsIteratif(x, y).Panjang
		if hasil != harapan {
			t.Fatalf("panjangLCS(%v,%v) = %d, seharusnya %d", x, y, hasil, harapan)
		}
	}
}

// ==================== TEST: PEMBANDING ACAK ====================

// TestHitungJumlahTrial menguji penentuan jumlah trial pembanding acak.
func TestHitungJumlahTrial(t *testing.T) {
	daftarKasus := []struct {
		n, diminta, minimum int
		anggaran            int64
		harapan             int
	}{
		{500, 30, 5, 1e9, 30},
		{5000, 30, 5, 1e9, 30},
		{10000, 30, 5, 1e9, 10},
		{17660, 30, 5, 1e9, 5},
		{100, 30, 5, 0, 30},
		{100, 3, 5, 1e9, 3},
	}
	for i := 0; i < len(daftarKasus); i++ {
		kasus := daftarKasus[i]
		hasil := hitungJumlahTrial(kasus.n, kasus.diminta, kasus.minimum, kasus.anggaran)
		if hasil != kasus.harapan {
			t.Errorf("hitungJumlahTrial(n=%d) = %d, seharusnya %d", kasus.n, hasil, kasus.harapan)
		}
	}
}

// TestPembandingAcak menguji hasil pembanding acak yang deterministik dan wajar.
func TestPembandingAcak(t *testing.T) {
	x := rand.New(rand.NewSource(1)).Perm(400)
	a := hitungPembanding(x, 5, 42)
	b := hitungPembanding(x, 5, 42)
	if !samaPersis(a.DaftarPanjang, b.DaftarPanjang) || a.RataRataPanjang != b.RataRataPanjang {
		t.Fatal("pembanding acak harus deterministik untuk seed yang sama")
	}
	if a.JumlahTrial != 5 || len(a.DaftarPanjang) != 5 || a.PanjangMin < 1 || a.PanjangMaks > 400 || a.PanjangMin > a.PanjangMaks {
		t.Fatalf("pembanding tidak wajar: %+v", a)
	}
	if a.RataRataPanjang < 20 || a.RataRataPanjang > 60 {
		t.Errorf("rata-rata LCS acak %.1f jauh dari 2√n = %.1f", a.RataRataPanjang, a.Teoretis)
	}
	kosong := hitungPembanding(nil, 5, 1)
	if kosong.RataRataPanjang != 0 || len(kosong.DaftarPanjang) != 0 {
		t.Errorf("sequence kosong: %+v", kosong)
	}
}

// ==================== TEST: BENCHMARK ====================

// TestPasanganSintetisAdalahPermutasi menguji pasangan sintetis berupa permutasi yang deterministik.
func TestPasanganSintetisAdalahPermutasi(t *testing.T) {
	for pola := range daftarPola {
		if pola == polaDataset {
			continue
		}
		x, y, pesanGagal := buatPasanganSintetis(pola, 237, 42)
		if pesanGagal != "" {
			t.Fatal(pesanGagal)
		}
		pesan := cekInvariant(x, y)
		if pesan != "" {
			t.Errorf("pola %s bukan permutasi dari set yang sama: %s", pola, pesan)
		}
		x2, y2, pesanGagal2 := buatPasanganSintetis(pola, 237, 42)
		if pesanGagal2 != "" || !samaPersis(x, x2) || !samaPersis(y, y2) {
			t.Fatalf("pola %s tidak deterministik", pola)
		}
	}
}

// TestUkurKeduaAlgoritma menguji pengukuran benchmark kedua algoritma.
func TestUkurKeduaAlgoritma(t *testing.T) {
	x, y, pesanGagal := buatPasanganSintetis(polaAcak, 200, 1)
	if pesanGagal != "" {
		t.Fatal(pesanGagal)
	}
	hasil, pesanGagal := ukurKeduaAlgoritma(x, y, 3)
	if pesanGagal != "" {
		t.Fatal(pesanGagal)
	}
	if !hasil.Valid || hasil.IteratifNs <= 0 || hasil.RekursifNs <= 0 || hasil.AlokasiIteratif == 0 {
		t.Fatalf("pengukuran tidak lengkap: %+v", hasil)
	}
}

// ukuranBenchmark adalah daftar ukuran input untuk benchmark Go.
var ukuranBenchmark = []int{100, 500, 1000}

// BenchmarkIterative mengukur performa LCS iteratif pada data sintetis acak.
func BenchmarkIterative(b *testing.B) {
	for k := 0; k < len(ukuranBenchmark); k++ {
		n := ukuranBenchmark[k]
		x, y, pesanGagal := buatPasanganSintetis(polaAcak, n, 42)
		if pesanGagal != "" {
			b.Fatal(pesanGagal)
		}
		b.Run(fmt.Sprintf("random/n=%d", n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				lcsIteratif(x, y)
			}
		})
	}
}

// BenchmarkRecursiveMemo mengukur performa LCS rekursif pada data sintetis acak.
func BenchmarkRecursiveMemo(b *testing.B) {
	for k := 0; k < len(ukuranBenchmark); k++ {
		n := ukuranBenchmark[k]
		x, y, pesanGagal := buatPasanganSintetis(polaAcak, n, 42)
		if pesanGagal != "" {
			b.Fatal(pesanGagal)
		}
		b.Run(fmt.Sprintf("random/n=%d", n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				lcsRekursif(x, y)
			}
		})
	}
}

// BenchmarkDataset mengukur performa kedua algoritma LCS pada dataset FIFA 23 asli.
func BenchmarkDataset(b *testing.B) {
	if !adaFile(lokasiDatasetAsli) {
		b.Skip("dataset tidak ditemukan")
	}
	ds, pesanGagal := MuatDatasetDariFile(lokasiDatasetAsli)
	if pesanGagal != "" {
		b.Fatal(pesanGagal)
	}
	for k := 0; k < len(ukuranBenchmark); k++ {
		n := ukuranBenchmark[k]
		konfigurasi := KonfigurasiPopulasi{Mode: modeSampel, UkuranSampel: n, Seed: 42}
		populasi, pesanGagal := bentukPopulasi(ds.DaftarPemain, konfigurasi, 0)
		if pesanGagal != "" {
			b.Fatal(pesanGagal)
		}
		pasangan, pesanGagal := bentukRanking(populasi.DaftarPemain, tieBreakUtama)
		if pesanGagal != "" {
			b.Fatal(pesanGagal)
		}
		b.Run(fmt.Sprintf("iterative/n=%d", n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				lcsIteratif(pasangan.X, pasangan.Y)
			}
		})
		b.Run(fmt.Sprintf("recursive/n=%d", n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				lcsRekursif(pasangan.X, pasangan.Y)
			}
		})
	}
}

// TestSampelMelebihiDataTersedia menguji permintaan sampel yang lebih besar dari data tersedia.
func TestSampelMelebihiDataTersedia(t *testing.T) {
	daftar := buatPemainUji(8)
	populasi, pesanGagal := bentukPopulasi(daftar, KonfigurasiPopulasi{Mode: modeSampel, UkuranSampel: 100, Seed: 42}, 10)
	if pesanGagal != "" {
		t.Fatal(pesanGagal)
	}
	if populasi.Ukuran != 8 || len(populasi.DaftarPemain) != 8 || populasi.UkuranSetelahFilter != 8 {
		t.Errorf("ukuran = %d, seharusnya semua 8 pemain", populasi.Ukuran)
	}
	if populasi.UkuranSampel != 100 {
		t.Errorf("jumlah yang diminta = %d, seharusnya tetap tercatat 100", populasi.UkuranSampel)
	}
	if !strings.Contains(populasi.Kriteria, "8") || !strings.Contains(populasi.Kriteria, "diminta 100") {
		t.Errorf("kriteria tidak menjelaskan jumlah yang kurang: %q", populasi.Kriteria)
	}
}

// ==================== TEST: HTTP HANDLER ====================

const csvUjiServer = `ID,Name,Age,Overall,Potential,Club,Position
101,Player A,20,91,95,Club X,ST
102,Player B,25,89,90,Club X,GK
103,Player C,22,87,93,Club Y,ST
104,Player D,30,85,88,Club Y,GK
105,Player E,19,83,91,Club Y,ST
`

// siapkanServerUji menyiapkan server uji dengan data pemain buatan.
func siapkanServerUji(t *testing.T) http.Handler {
	t.Helper()
	ds, pesanGagal := MuatDatasetDariTeks(strings.NewReader(csvUjiServer))
	if pesanGagal != "" {
		t.Fatal(pesanGagal)
	}
	ds.NamaFile = "test.csv"
	batas := Batas{MaksPopulasi: 4, MaksUkuranBenchmark: 100, MaksJumlahUkuran: 5, MaksPengulangan: 5, MaksDP: 5}
	pesanGagal = SiapkanServer(ds, "", batas, "../..")
	if pesanGagal != "" {
		t.Fatal(pesanGagal)
	}
	return DaftarRute()
}

// kirimPOST mengirim request POST ke handler uji.
func kirimPOST(handler http.Handler, alamat, body string) *httptest.ResponseRecorder {
	rekaman := httptest.NewRecorder()
	handler.ServeHTTP(rekaman, httptest.NewRequest(http.MethodPost, alamat, strings.NewReader(body)))
	return rekaman
}

// TestHalamanTampil menguji semua halaman HTML berhasil dirender.
func TestHalamanTampil(t *testing.T) {
	handler := siapkanServerUji(t)
	daftarHalaman := []string{"/", "/analisis", "/performance"}
	for i := 0; i < len(daftarHalaman); i++ {
		rekaman := httptest.NewRecorder()
		handler.ServeHTTP(rekaman, httptest.NewRequest(http.MethodGet, daftarHalaman[i], nil))
		isi := rekaman.Body.String()
		if rekaman.Code != 200 || !strings.Contains(isi, "FIFA 23 LCS Analyzer") || !strings.Contains(isi, "</html>") {
			t.Errorf("%s: status %d", daftarHalaman[i], rekaman.Code)
		}
	}
}

// TestHalamanLamaDialihkan menguji redirect alamat halaman lama ke halaman baru.
func TestHalamanLamaDialihkan(t *testing.T) {
	handler := siapkanServerUji(t)
	daftarKasus := [][2]string{
		{"/ranking?mode=sample&n=5", "/analisis?mode=sample&n=5#ranking"},
		{"/analysis", "/analisis#lcs"},
		{"/dp?n=3", "/analisis?n=3#dp"},
		{"/dataset", "/"},
	}
	for i := 0; i < len(daftarKasus); i++ {
		rekaman := httptest.NewRecorder()
		handler.ServeHTTP(rekaman, httptest.NewRequest(http.MethodGet, daftarKasus[i][0], nil))
		tujuan := rekaman.Header().Get("Location")
		if rekaman.Code != http.StatusFound || tujuan != daftarKasus[i][1] {
			t.Errorf("%s → status %d, tujuan %q, seharusnya %q", daftarKasus[i][0], rekaman.Code, tujuan, daftarKasus[i][1])
		}
	}
}

// TestTabelDPCuplikan menguji tabel DP untuk populasi yang lebih besar dari MaksDP.
func TestTabelDPCuplikan(t *testing.T) {
	handler := siapkanServerUji(t)
	batasAplikasi.MaksDP = 3
	rekaman := kirimPOST(handler, "/api/lcs/dp-table", `{"population":{"mode":"sample","sample_size":4,"seed":42}}`)
	if rekaman.Code != 200 {
		t.Fatalf("status %d: %s", rekaman.Code, rekaman.Body)
	}
	var respons ResponsDP
	gagal := json.Unmarshal(rekaman.Body.Bytes(), &respons)
	if gagal != nil {
		t.Fatal(gagal)
	}
	if len(respons.X) != 3 || len(respons.Y) != 3 || respons.Populasi.Ukuran != 4 {
		t.Fatalf("x=%d y=%d populasi=%d, seharusnya cuplikan 3 dari 4", len(respons.X), len(respons.Y), respons.Populasi.Ukuran)
	}
	utama, pesanGagal := bentukPopulasi(dataset.DaftarPemain, KonfigurasiPopulasi{Mode: modeSampel, UkuranSampel: 4, Seed: 42}, 0)
	if pesanGagal != "" {
		t.Fatal(pesanGagal)
	}
	anggota := make(map[int]bool)
	for i := 0; i < len(utama.DaftarPemain); i++ {
		anggota[utama.DaftarPemain[i].ID] = true
	}
	for i := 0; i < len(respons.X); i++ {
		if !anggota[respons.X[i].ID] {
			t.Errorf("pemain %d di cuplikan bukan anggota populasi utama", respons.X[i].ID)
		}
	}
}

// TestBandingkanRankingLengkap menguji response lengkap API perbandingan ranking.
func TestBandingkanRankingLengkap(t *testing.T) {
	handler := siapkanServerUji(t)
	rekaman := kirimPOST(handler, "/api/ranking/compare", `{"population":{"mode":"all_valid","filters":{"club":"Club Y"}}}`)
	if rekaman.Code != 200 {
		t.Fatalf("status %d: %s", rekaman.Code, rekaman.Body)
	}
	var respons ResponsBandingkan
	gagal := json.Unmarshal(rekaman.Body.Bytes(), &respons)
	if gagal != nil {
		t.Fatal(gagal)
	}
	if respons.UkuranPopulasi != 3 || !respons.HasilSama || !respons.Validasi.IteratifValid || !respons.Validasi.RekursifValid {
		t.Fatalf("hasil tidak valid: %+v", respons)
	}
	if respons.PanjangLCS != 2 {
		t.Errorf("panjang LCS = %d, seharusnya 2", respons.PanjangLCS)
	}
	p := respons.Pembanding
	if p.JumlahTrial != TrialPembandingDefault || p.TrialDiminta != TrialPembandingDefault ||
		len(p.DaftarPanjang) != TrialPembandingDefault || p.RataRataPanjang <= 0 || p.Rasio <= 0 {
		t.Errorf("pembanding acak tidak lengkap: %+v", p)
	}
	uji := respons.UjiTieBreak
	if uji == nil || uji.PanjangUtama != respons.PanjangLCS || uji.Selisih != uji.PanjangAlternatif-uji.PanjangUtama || uji.PanjangAlternatif < 1 {
		t.Errorf("uji sensitivitas tie-breaker tidak lengkap: %+v", uji)
	}
}

// TestBandingkanRankingInputSalah menguji penolakan request perbandingan ranking yang salah.
func TestBandingkanRankingInputSalah(t *testing.T) {
	handler := siapkanServerUji(t)
	daftarBody := []string{
		`{"population":{"mode":"all_valid"}}`,                        // 5 > batas 4
		`{"population":{"mode":"sample","sample_size":0}}`,           // nol
		`{"population":{"mode":"sample","sample_size":-1}}`,          // negatif
		`{"population":{"mode":"sample","sample_size":10}}`,          // 5 pemain tersedia, > batas 4
		`{"population":{"mode":"top_n"}}`,                            // mode tidak dikenal
		`{"population":{"filters":{"position":"CB"}}}`,               // filter kosong
		`{"population":{"mode":"sample","sample_size":2},"ids":[1]}`, // field tak dikenal (ID dari browser)
		`bukan json`,
	}
	for i := 0; i < len(daftarBody); i++ {
		rekaman := kirimPOST(handler, "/api/ranking/compare", daftarBody[i])
		if rekaman.Code != http.StatusBadRequest {
			t.Errorf("%s → status %d, seharusnya 400 (%s)", daftarBody[i], rekaman.Code, rekaman.Body)
		}
	}
}

// TestTabelDPDanBenchmark menguji API tabel DP dan API benchmark.
func TestTabelDPDanBenchmark(t *testing.T) {
	handler := siapkanServerUji(t)
	rekaman := kirimPOST(handler, "/api/lcs/dp-table", `{"population":{"mode":"sample","sample_size":5,"seed":1}}`)
	if rekaman.Code != 200 {
		t.Fatalf("dp-table status %d: %s", rekaman.Code, rekaman.Body)
	}
	var responsDP ResponsDP
	gagal := json.Unmarshal(rekaman.Body.Bytes(), &responsDP)
	if gagal != nil {
		t.Fatal(gagal)
	}
	if len(responsDP.Tabel) != 6 || responsDP.PanjangLCS != 3 {
		t.Errorf("tabel DP salah: baris=%d lcs=%d", len(responsDP.Tabel), responsDP.PanjangLCS)
	}
	rekaman = kirimPOST(handler, "/api/benchmark", `{"sizes":[3,5],"repetitions":2,"seed":1,"pattern":"dataset"}`)
	if rekaman.Code != 200 {
		t.Fatalf("benchmark status %d: %s", rekaman.Code, rekaman.Body)
	}
	rekaman = kirimPOST(handler, "/api/benchmark", `{"sizes":[1000],"repetitions":2,"pattern":"random"}`)
	if rekaman.Code != 400 {
		t.Errorf("ukuran di atas batas harus ditolak, status %d", rekaman.Code)
	}
}
