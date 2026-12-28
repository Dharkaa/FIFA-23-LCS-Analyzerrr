// Package tubes berisi backend FIFA 23 LCS Analyzer: dataset, populasi, ranking,
// LCS iteratif dan rekursif, benchmark, serta HTTP handler.
package tubes

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"math"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// ==================== KONSTANTA ====================

// URLSumber adalah halaman Kaggle sumber dataset.
const URLSumber = "https://www.kaggle.com/datasets/bryanb/fifa-player-stats-database/data?select=FIFA23_official_data.csv"

const (
	ratingMin  = 1
	ratingMaks = 99
)

const maksMasalahDiRingkasan = 100

const (
	modeSemuaValid = "all_valid" // semua pemain valid setelah filter
	modeSampel     = "sample"    // sampel deterministik berukuran N dengan seed
)

const (
	tieBreakUtama      = 0 // Player ID ascending (aturan utama seluruh hasil proyek)
	tieBreakAlternatif = 1 // Player ID descending (hanya untuk uji sensitivitas)
)

const (
	teksTieBreakUtama      = "Overall/Potential descending, lalu Player ID ascending jika nilai sama"
	teksTieBreakAlternatif = "Overall/Potential descending, lalu Player ID descending jika nilai sama"
)

const (
	TrialPembandingDefault = 30         // jumlah trial default
	trialPembandingMin     = 5          // trial minimum walau N besar
	anggaranSelPembanding  = 1000000000 // anggaran total sel DP seluruh trial
)

const (
	polaDataset       = "dataset"        // sampel FIFA 23 → ranking Overall vs Potential
	polaHampirSama    = "near_identical" // ranking hampir sama (sedikit pertukaran)
	polaAcak          = "random"         // permutasi acak (banyak perubahan urutan)
	polaPerpindahBlok = "block_moves"    // beberapa blok elemen berpindah posisi
)

const (
	durasiSampelMinNs    = int64(time.Millisecond)
	maksUlangDalamSampel = 1 << 20
)

const maksUkuranBody = 1 << 20

// ==================== VARIABEL GLOBAL ====================
var kolomWajib = []string{"ID", "Name", "Overall", "Potential"}

var daftarPola = map[string]string{
	polaDataset:       "Data FIFA 23: ranking Overall vs Potential",
	polaHampirSama:    "Sintetis: ranking hampir sama (±2% pasangan bertukar)",
	polaAcak:          "Sintetis: permutasi acak (banyak perubahan urutan)",
	polaPerpindahBlok: "Sintetis: 10 blok elemen diacak posisinya",
}

var (
	dataset         *Dataset
	pesanGagalMuat  string
	batasAplikasi   Batas
	templateHalaman map[string]*template.Template
	folderStatic    string
	antreanHitung   chan bool
)

// ==================== TIPE DATA: DATASET ====================

type Pemain struct {
	ID        int    `json:"id"`
	Nama      string `json:"name"`
	Overall   int    `json:"overall"`
	Potential int    `json:"potential"`

	Klub   string `json:"club,omitempty"`
	Posisi string `json:"position,omitempty"`
	Usia   int    `json:"age,omitempty"`
}

type MasalahBaris struct {
	Baris  int    `json:"line"`
	ID     string `json:"id,omitempty"`
	Alasan string `json:"reason"`
}

type Dataset struct {
	NamaFile   string
	LokasiFile string
	Kolom      []string
	AdaBOM     bool

	AdaKlub   bool
	AdaPosisi bool
	AdaUsia   bool

	DaftarPemain []Pemain

	BarisDibaca int
	Ditolak     []MasalahBaris
	Peringatan  []MasalahBaris
	IDDuplikat  []int
}

type Ringkasan struct {
	NamaDataset      string         `json:"dataset"`
	NamaFile         string         `json:"file"`
	LokasiFile       string         `json:"path"`
	URLSumber        string         `json:"source_url"`
	BarisDibaca      int            `json:"rows_read"`
	JumlahPemain     int            `json:"player_count"`
	JumlahIDUnik     int            `json:"unique_ids"`
	JumlahDitolak    int            `json:"rejected_count"`
	JumlahPeringatan int            `json:"warning_count"`
	Valid            bool           `json:"valid"`
	Status           string         `json:"status"`
	JumlahKolom      int            `json:"column_count"`
	Kolom            []string       `json:"columns"`
	KolomWajib       []string       `json:"required_columns"`
	KolomOpsional    []string       `json:"optional_columns_available"`
	OverallMin       int            `json:"overall_min"`
	OverallMaks      int            `json:"overall_max"`
	PotentialMin     int            `json:"potential_min"`
	PotentialMaks    int            `json:"potential_max"`
	AdaBOM           bool           `json:"has_bom"`
	IDDuplikat       []int          `json:"duplicate_ids"`
	BarisDitolak     []MasalahBaris `json:"rejected_rows"`
	Peringatan       []MasalahBaris `json:"warnings"`
	MasalahDipotong  bool           `json:"issues_truncated"`
}

type kandidatPemain struct {
	baris  int
	pemain Pemain
}

// ==================== TIPE DATA: POPULASI DAN RANKING ====================
type FilterPopulasi struct {
	Posisi   *string `json:"position"`
	Klub     *string `json:"club"`
	UsiaMin  *int    `json:"age_min"`
	UsiaMaks *int    `json:"age_max"`
}

type KonfigurasiPopulasi struct {
	Mode         string         `json:"mode"`
	UkuranSampel int            `json:"sample_size"`
	Seed         int64          `json:"seed"`
	Filter       FilterPopulasi `json:"filters"`
}

type Populasi struct {
	DaftarPemain        []Pemain       `json:"-"`
	Mode                string         `json:"mode"`
	Ukuran              int            `json:"size"`
	UkuranSetelahFilter int            `json:"filtered_size"`
	UkuranSampel        int            `json:"sample_size,omitempty"`
	Seed                int64          `json:"seed"`
	Filter              FilterPopulasi `json:"filters"`
	Kriteria            string         `json:"criteria"`
}

type PasanganRanking struct {
	RankingOverall   []Pemain
	RankingPotential []Pemain
	X                []int
	Y                []int
}

type Pembanding struct {
	JumlahTrial       int     `json:"trials"`
	TrialDiminta      int     `json:"requested_trials"`
	Seed              int64   `json:"seed"`
	DaftarPanjang     []int   `json:"lengths"`
	RataRataPanjang   float64 `json:"mean_length"`
	PanjangMin        int     `json:"min_length"`
	PanjangMaks       int     `json:"max_length"`
	RataRataKemiripan float64 `json:"mean_similarity_percent"`
	Teoretis          float64 `json:"theoretical_2sqrt_n"`
}

// ==================== TIPE DATA: BENCHMARK ====================

type Pengukuran struct {
	N                      int     `json:"n"`
	M                      int     `json:"m"`
	Pengulangan            int     `json:"repetitions"`
	PanjangLCS             int     `json:"lcs_length"`
	IteratifNs             int64   `json:"iterative_ns"`
	RekursifNs             int64   `json:"recursive_memo_ns"`
	IteratifMinNs          int64   `json:"iterative_min_ns"`
	RekursifMinNs          int64   `json:"recursive_memo_min_ns"`
	AlokasiIteratif        uint64  `json:"iterative_alloc_bytes"`
	AlokasiRekursif        uint64  `json:"recursive_memo_alloc_bytes"`
	RasioSelRekursif       float64 `json:"recursive_cells_ratio"`
	UlangPerSampelIteratif int     `json:"iterative_runs_per_sample"`
	UlangPerSampelRekursif int     `json:"recursive_memo_runs_per_sample"`
	HasilSama              bool    `json:"results_match"`
	Valid                  bool    `json:"valid"`
}

type Lingkungan struct {
	VersiGo    string `json:"go_version"`
	OS         string `json:"os"`
	Arsitektur string `json:"arch"`
	JumlahCPU  int    `json:"num_cpu"`
	ModelCPU   string `json:"cpu_model,omitempty"`
	Pewaktu    string `json:"timer"`
	Statistik  string `json:"statistic"`
}

// ==================== TIPE DATA: SERVER DAN API ====================

type Batas struct {
	MaksPopulasi        int `json:"max_population"`
	MaksUkuranBenchmark int `json:"max_benchmark_n"`
	MaksJumlahUkuran    int `json:"max_benchmark_sizes"`
	MaksPengulangan     int `json:"max_repetitions"`
	MaksDP              int `json:"max_dp"`
	TrialPembanding     int `json:"baseline_trials"`
}

type DataHalaman struct {
	Judul          string
	Aktif          string
	Ringkasan      *Ringkasan
	PesanGagalMuat string
	Batas          Batas
}

type PilihanFilter struct {
	Nilai  string `json:"value"`
	Jumlah int    `json:"count"`
}

type PermintaanBandingkan struct {
	Populasi KonfigurasiPopulasi `json:"population"`
}

type PermintaanBenchmark struct {
	DaftarUkuran []int  `json:"sizes"`
	Pengulangan  int    `json:"repetitions"`
	Seed         int64  `json:"seed"`
	Pola         string `json:"pattern"`
}

type BarisPemain struct {
	Pemain
	PeringkatOverall   int  `json:"rank_overall"`
	PeringkatPotential int  `json:"rank_potential"`
	MasukLCS           bool `json:"in_lcs"`
}

type HasilAlgoritma struct {
	Nama       string `json:"name"`
	IDLCS      []int  `json:"lcs_ids"`
	Panjang    int    `json:"length"`
	WaktuNs    int64  `json:"runtime_ns"`
	Valid      bool   `json:"valid"`
	PesanGagal string `json:"error,omitempty"`
}

type Validasi struct {
	PopulasiSama  bool     `json:"same_population"`
	PanjangSama   bool     `json:"same_length"`
	IteratifValid bool     `json:"iterative_valid"`
	RekursifValid bool     `json:"recursive_valid"`
	SequenceSama  bool     `json:"sequences_identical"`
	DaftarPesan   []string `json:"messages"`
}

type UjiSensitivitas struct {
	AturanUtama         string  `json:"main_rule"`
	AturanAlternatif    string  `json:"alt_rule"`
	PanjangUtama        int     `json:"main_length"`
	PanjangAlternatif   int     `json:"alt_length"`
	Selisih             int     `json:"delta"`
	KemiripanUtama      float64 `json:"main_similarity_percent"`
	KemiripanAlternatif float64 `json:"alt_similarity_percent"`
	SeriOverall         int     `json:"tied_overall"`
	SeriPotential       int     `json:"tied_potential"`
}

type TampilanPembanding struct {
	Pembanding
	Rasio float64 `json:"ratio"`
}

type ResponsBandingkan struct {
	Populasi            *Populasi          `json:"population"`
	UkuranPopulasi      int                `json:"population_size"`
	TieBreak            string             `json:"tie_break"`
	DaftarPemain        []BarisPemain      `json:"players"`
	RankingOverall      []int              `json:"ranking_overall"`
	RankingPotential    []int              `json:"ranking_potential"`
	Iteratif            HasilAlgoritma     `json:"iterative"`
	Rekursif            HasilAlgoritma     `json:"recursive"`
	PanjangLCS          int                `json:"lcs_length"`
	PersenKemiripan     float64            `json:"similarity_percent"`
	CatatanKemiripan    string             `json:"similarity_note"`
	JumlahPeringkatSama int                `json:"same_rank_count"`
	HasilSama           bool               `json:"results_match"`
	Validasi            Validasi           `json:"validation"`
	Pembanding          TampilanPembanding `json:"baseline"`
	UjiTieBreak         *UjiSensitivitas   `json:"tie_sensitivity,omitempty"`
}

type PemainDP struct {
	ID     int    `json:"id"`
	Nama   string `json:"name"`
	Rating int    `json:"rating"`
}

type ResponsDP struct {
	Populasi    *Populasi  `json:"population"`
	X           []PemainDP `json:"x"`
	Y           []PemainDP `json:"y"`
	Tabel       [][]int32  `json:"table"`
	Memo        [][]int32  `json:"memo"`
	Jalur       []Sel      `json:"path"`
	IDLCS       []int      `json:"lcs_ids"`
	PanjangLCS  int        `json:"lcs_length"`
	TotalSel    int        `json:"total_cells"`
	SelDihitung int        `json:"recursive_computed_cells"`
}

type ResponsBenchmark struct {
	Pola             string       `json:"pattern"`
	KeteranganPola   string       `json:"pattern_label"`
	Seed             int64        `json:"seed"`
	Pengulangan      int          `json:"repetitions"`
	DaftarPengukuran []Pengukuran `json:"measurements"`
	Lingkungan       Lingkungan   `json:"environment"`
	TotalMs          int64        `json:"total_ms"`
}

type pesanGagalJSON struct {
	Pesan string `json:"error"`
}

// ==================== FUNCTION BANTU ====================

// ubahKeAngka mengubah teks menjadi bilangan bulat.
func ubahKeAngka(teks string) (int, bool) {
	if teks == "" {
		return 0, false
	}
	negatif := false
	mulai := 0
	if teks[0] == '+' || teks[0] == '-' {
		negatif = teks[0] == '-'
		mulai = 1
	}
	if mulai == len(teks) {
		return 0, false
	}
	const batasAtas = math.MaxInt64 / 10
	nilai := 0
	for i := mulai; i < len(teks); i++ {
		karakter := teks[i]
		if karakter < '0' || karakter > '9' {
			return 0, false
		}
		digit := int(karakter - '0')
		if nilai > batasAtas || nilai*10 > math.MaxInt64-digit {
			return 0, false
		}
		nilai = nilai*10 + digit
	}
	if negatif {
		nilai = -nilai
	}
	return nilai, true
}

// gabungkanAngka mengubah [3, 5, 9] menjadi teks "3, 5, 9".
func gabungkanAngka(daftar []int) string {
	teks := make([]string, len(daftar))
	for i := 0; i < len(daftar); i++ {
		teks[i] = strconv.Itoa(daftar[i])
	}
	return strings.Join(teks, ", ")
}

// samaPersis memeriksa apakah dua daftar angka identik.
func samaPersis(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// salinDaftarAngka membuat salinan daftar angka.
func salinDaftarAngka(daftar []int) []int {
	salinan := make([]int, len(daftar))
	copy(salinan, daftar)
	return salinan
}

// ==================== PEMBACAAN DATASET CSV ====================

// MuatDatasetDariFile membaca dan memvalidasi dataset dari file CSV.
func MuatDatasetDariFile(lokasi string) (*Dataset, string) {
	file, gagal := os.Open(lokasi)
	if gagal != nil {
		return nil, fmt.Sprintf("file dataset tidak dapat dibuka (%s): %v", lokasi, gagal)
	}
	defer file.Close()

	ds, pesanGagal := MuatDatasetDariTeks(file)
	if pesanGagal != "" {
		return nil, filepath.Base(lokasi) + ": " + pesanGagal
	}
	ds.LokasiFile = lokasi
	ds.NamaFile = filepath.Base(lokasi)
	return ds, ""
}

// MuatDatasetDariTeks membaca dan memvalidasi dataset CSV dari sebuah reader.
func MuatDatasetDariTeks(sumber io.Reader) (*Dataset, string) {
	pembaca := csv.NewReader(sumber)
	pembaca.FieldsPerRecord = -1

	header, gagal := pembaca.Read()
	if gagal == io.EOF {
		return nil, "file CSV kosong, header tidak ditemukan"
	}
	if gagal != nil {
		return nil, "header CSV tidak dapat dibaca: " + gagal.Error()
	}

	ds := &Dataset{}
	if len(header) > 0 && strings.HasPrefix(header[0], "\ufeff") {
		ds.AdaBOM = true
		header[0] = strings.TrimPrefix(header[0], "\ufeff")
	}

	indeksKolom := make(map[string]int)
	adaKolom := make(map[string]bool)
	for i := 0; i < len(header); i++ {
		nama := strings.TrimSpace(header[i])
		header[i] = nama
		if !adaKolom[nama] {
			indeksKolom[nama] = i
			adaKolom[nama] = true
		}
	}
	ds.Kolom = make([]string, len(header))
	copy(ds.Kolom, header)

	kolomHilang := []string{}
	for i := 0; i < len(kolomWajib); i++ {
		if !adaKolom[kolomWajib[i]] {
			kolomHilang = append(kolomHilang, kolomWajib[i])
		}
	}
	if len(kolomHilang) > 0 {
		return nil, "kolom wajib tidak ditemukan pada header: " + strings.Join(kolomHilang, ", ")
	}
	ds.AdaKlub = adaKolom["Club"]
	ds.AdaPosisi = adaKolom["Position"]
	ds.AdaUsia = adaKolom["Age"]

	daftarKandidat := []kandidatPemain{}
	for {
		isiBaris, gagalBaca := pembaca.Read()
		if gagalBaca == io.EOF {
			break
		}
		if gagalBaca != nil {
			nomor := 0
			kesalahanCSV, adalahKesalahanCSV := gagalBaca.(*csv.ParseError)
			if adalahKesalahanCSV {
				nomor = kesalahanCSV.StartLine
			}
			ds.BarisDibaca++
			ds.Ditolak = append(ds.Ditolak, MasalahBaris{Baris: nomor, Alasan: "baris CSV rusak: " + gagalBaca.Error()})
			continue
		}
		ds.BarisDibaca++
		nomorBaris := ambilNomorBaris(pembaca.FieldPos(0))

		if len(isiBaris) != len(header) {
			ds.Ditolak = append(ds.Ditolak, MasalahBaris{
				Baris:  nomorBaris,
				Alasan: fmt.Sprintf("jumlah kolom %d, seharusnya %d", len(isiBaris), len(header)),
			})
			continue
		}

		idMentah := strings.TrimSpace(isiBaris[indeksKolom["ID"]])
		pemain, alasan := bacaDataInti(isiBaris, indeksKolom)
		if alasan != "" {
			ds.Ditolak = append(ds.Ditolak, MasalahBaris{Baris: nomorBaris, ID: idMentah, Alasan: alasan})
			continue
		}
		if ds.AdaKlub {
			pemain.Klub = rapikanTeks(isiBaris[indeksKolom["Club"]])
		}
		if ds.AdaPosisi {
			pemain.Posisi = rapikanPosisi(isiBaris[indeksKolom["Position"]])
		}
		if ds.AdaUsia {
			usiaMentah := strings.TrimSpace(isiBaris[indeksKolom["Age"]])
			usia, berhasil := ubahKeAngka(usiaMentah)
			if !berhasil || usia < 10 || usia > 60 {
				ds.Peringatan = append(ds.Peringatan, MasalahBaris{
					Baris:  nomorBaris,
					ID:     idMentah,
					Alasan: fmt.Sprintf("Age %q tidak valid; usia dikosongkan (pemain tetap dipakai)", usiaMentah),
				})
			} else {
				pemain.Usia = usia
			}
		}
		daftarKandidat = append(daftarKandidat, kandidatPemain{baris: nomorBaris, pemain: pemain})
	}

	barisPerID := make(map[int][]int)
	for i := 0; i < len(daftarKandidat); i++ {
		id := daftarKandidat[i].pemain.ID
		barisPerID[id] = append(barisPerID[id], daftarKandidat[i].baris)
	}
	for i := 0; i < len(daftarKandidat); i++ {
		kandidat := daftarKandidat[i]
		daftarBaris := barisPerID[kandidat.pemain.ID]
		if len(daftarBaris) > 1 {
			ds.Ditolak = append(ds.Ditolak, MasalahBaris{
				Baris:  kandidat.baris,
				ID:     strconv.Itoa(kandidat.pemain.ID),
				Alasan: fmt.Sprintf("ID duplikat (muncul di baris %s)", gabungkanAngka(daftarBaris)),
			})
			continue
		}
		ds.DaftarPemain = append(ds.DaftarPemain, kandidat.pemain)
	}
	for id, daftarBaris := range barisPerID {
		if len(daftarBaris) > 1 {
			ds.IDDuplikat = append(ds.IDDuplikat, id)
		}
	}
	ds.IDDuplikat = urutkanAngka(ds.IDDuplikat)
	ds.Ditolak = urutkanMasalahBerdasarkanBaris(ds.Ditolak)
	ds.DaftarPemain = urutkanPemainBerdasarkanID(ds.DaftarPemain)
	return ds, ""
}

// ambilNomorBaris mengambil nomor baris dari hasil FieldPos.
func ambilNomorBaris(baris, kolom int) int {
	return baris
}

// bacaDataInti membaca kolom wajib (ID, Name, Overall, Potential) dari satu baris CSV.
func bacaDataInti(isiBaris []string, indeksKolom map[string]int) (Pemain, string) {
	var pemain Pemain
	idMentah := strings.TrimSpace(isiBaris[indeksKolom["ID"]])
	if idMentah == "" {
		return pemain, "ID kosong"
	}
	id, berhasil := ubahKeAngka(idMentah)
	if !berhasil || id <= 0 {
		return pemain, fmt.Sprintf("ID %q bukan bilangan bulat positif", idMentah)
	}
	pemain.ID = id

	pemain.Nama = rapikanTeks(isiBaris[indeksKolom["Name"]])
	if pemain.Nama == "" {
		return pemain, "Name kosong"
	}

	overall, alasan := bacaRating(isiBaris[indeksKolom["Overall"]], "Overall")
	if alasan != "" {
		return pemain, alasan
	}
	pemain.Overall = overall

	potential, alasan := bacaRating(isiBaris[indeksKolom["Potential"]], "Potential")
	if alasan != "" {
		return pemain, alasan
	}
	pemain.Potential = potential
	return pemain, ""
}

// bacaRating membaca dan memvalidasi nilai Overall/Potential.
func bacaRating(mentah, namaKolom string) (int, string) {
	mentah = strings.TrimSpace(mentah)
	nilai, berhasil := ubahKeAngka(mentah)
	if !berhasil {
		return 0, fmt.Sprintf("%s %q bukan bilangan bulat", namaKolom, mentah)
	}
	if nilai < ratingMin || nilai > ratingMaks {
		return 0, fmt.Sprintf("%s %d di luar rentang %d–%d", namaKolom, nilai, ratingMin, ratingMaks)
	}
	return nilai, ""
}

// rapikanTeks merapikan teks dan mengosongkan nilai "nan"/"null".
func rapikanTeks(teks string) string {
	teks = strings.TrimSpace(teks)
	if strings.EqualFold(teks, "nan") || strings.EqualFold(teks, "null") {
		return ""
	}
	return teks
}

// rapikanPosisi membersihkan nilai kolom Position dari tag HTML.
func rapikanPosisi(teks string) string {
	posisiTanda := strings.LastIndex(teks, ">")
	if posisiTanda >= 0 {
		teks = teks[posisiTanda+1:]
	}
	return strings.ToUpper(rapikanTeks(teks))
}

// ==================== RINGKASAN DATASET ====================

// HitungRingkasan membuat ringkasan dataset untuk ditampilkan di website.
func HitungRingkasan(ds *Dataset) Ringkasan {
	ringkasan := Ringkasan{
		NamaDataset:      "FIFA 23 Official Data",
		NamaFile:         ds.NamaFile,
		LokasiFile:       ds.LokasiFile,
		URLSumber:        URLSumber,
		BarisDibaca:      ds.BarisDibaca,
		JumlahPemain:     len(ds.DaftarPemain),
		JumlahDitolak:    len(ds.Ditolak),
		JumlahPeringatan: len(ds.Peringatan),
		JumlahKolom:      len(ds.Kolom),
		Kolom:            ds.Kolom,
		KolomWajib:       kolomWajib,
		KolomOpsional:    kolomOpsionalYangAda(ds),
		AdaBOM:           ds.AdaBOM,
		IDDuplikat:       ds.IDDuplikat,
	}
	if ringkasan.IDDuplikat == nil {
		ringkasan.IDDuplikat = []int{}
	}

	idUnik := make(map[int]bool)
	for i := 0; i < len(ds.DaftarPemain); i++ {
		pemain := ds.DaftarPemain[i]
		idUnik[pemain.ID] = true
		if i == 0 || pemain.Overall < ringkasan.OverallMin {
			ringkasan.OverallMin = pemain.Overall
		}
		if i == 0 || pemain.Overall > ringkasan.OverallMaks {
			ringkasan.OverallMaks = pemain.Overall
		}
		if i == 0 || pemain.Potential < ringkasan.PotentialMin {
			ringkasan.PotentialMin = pemain.Potential
		}
		if i == 0 || pemain.Potential > ringkasan.PotentialMaks {
			ringkasan.PotentialMaks = pemain.Potential
		}
	}
	ringkasan.JumlahIDUnik = len(idUnik)

	ringkasan.BarisDitolak = potongDaftarMasalah(ds.Ditolak, &ringkasan.MasalahDipotong)
	ringkasan.Peringatan = potongDaftarMasalah(ds.Peringatan, &ringkasan.MasalahDipotong)

	if len(ds.DaftarPemain) == 0 {
		ringkasan.Valid = false
		ringkasan.Status = "Tidak ada pemain valid"
	} else if len(ds.Ditolak) > 0 {
		ringkasan.Valid = false
		ringkasan.Status = "Sebagian baris ditolak — periksa daftar baris tidak valid"
	} else {
		ringkasan.Valid = true
		ringkasan.Status = "Valid"
	}
	return ringkasan
}

// kolomOpsionalYangAda mengembalikan nama kolom opsional yang tersedia di header.
func kolomOpsionalYangAda(ds *Dataset) []string {
	hasil := []string{}
	if ds.AdaKlub {
		hasil = append(hasil, "Club")
	}
	if ds.AdaPosisi {
		hasil = append(hasil, "Position")
	}
	if ds.AdaUsia {
		hasil = append(hasil, "Age")
	}
	return hasil
}

// potongDaftarMasalah membatasi jumlah baris bermasalah yang dikirim ke browser.
func potongDaftarMasalah(daftar []MasalahBaris, dipotong *bool) []MasalahBaris {
	if len(daftar) > maksMasalahDiRingkasan {
		*dipotong = true
		return daftar[:maksMasalahDiRingkasan]
	}
	if daftar == nil {
		return []MasalahBaris{}
	}
	return daftar
}

// ==================== PEMBENTUKAN POPULASI ====================

// bentukPopulasi membentuk populasi pemain sesuai mode, filter, dan ukuran sampel.
func bentukPopulasi(daftarPemain []Pemain, konfigurasi KonfigurasiPopulasi, ukuranMaks int) (*Populasi, string) {
	if konfigurasi.Mode == "" {
		konfigurasi.Mode = modeSemuaValid
	}
	if konfigurasi.Mode != modeSemuaValid && konfigurasi.Mode != modeSampel {
		return nil, fmt.Sprintf("mode populasi %q tidak dikenal (gunakan %q atau %q)", konfigurasi.Mode, modeSemuaValid, modeSampel)
	}
	filter := rapikanFilter(konfigurasi.Filter)
	if filter.UsiaMin != nil && filter.UsiaMaks != nil && *filter.UsiaMin > *filter.UsiaMaks {
		return nil, fmt.Sprintf("age_min (%d) lebih besar dari age_max (%d)", *filter.UsiaMin, *filter.UsiaMaks)
	}

	tersaring := urutkanPemainBerdasarkanID(saringPemain(daftarPemain, filter))
	if len(tersaring) == 0 {
		return nil, "tidak ada pemain yang memenuhi filter"
	}

	populasi := &Populasi{
		Mode:                konfigurasi.Mode,
		UkuranSetelahFilter: len(tersaring),
		Seed:                konfigurasi.Seed,
		Filter:              filter,
	}

	if konfigurasi.Mode == modeSemuaValid {
		if ukuranMaks > 0 && len(tersaring) > ukuranMaks {
			return nil, fmt.Sprintf("populasi berisi %d pemain, melebihi batas aman %d. Gunakan mode sampel atau filter yang lebih sempit", len(tersaring), ukuranMaks)
		}
		populasi.DaftarPemain = tersaring
	} else {
		if konfigurasi.UkuranSampel <= 0 {
			return nil, "ukuran sampel harus lebih dari 0"
		}
		jumlahDiambil := konfigurasi.UkuranSampel
		if jumlahDiambil > len(tersaring) {
			jumlahDiambil = len(tersaring)
		}
		if ukuranMaks > 0 && jumlahDiambil > ukuranMaks {
			return nil, fmt.Sprintf("ukuran sampel %d melebihi batas aman %d", jumlahDiambil, ukuranMaks)
		}
		populasi.DaftarPemain = ambilSampel(tersaring, jumlahDiambil, konfigurasi.Seed)
		populasi.UkuranSampel = konfigurasi.UkuranSampel
	}
	populasi.Ukuran = len(populasi.DaftarPemain)
	populasi.Kriteria = jelaskanPopulasi(populasi)
	return populasi, ""
}

// lolosFilter memeriksa apakah satu pemain memenuhi semua filter.
func lolosFilter(pemain Pemain, filter FilterPopulasi) bool {
	if filter.Posisi != nil && !strings.EqualFold(pemain.Posisi, *filter.Posisi) {
		return false
	}
	if filter.Klub != nil && !strings.EqualFold(pemain.Klub, *filter.Klub) {
		return false
	}
	if filter.UsiaMin != nil && (pemain.Usia == 0 || pemain.Usia < *filter.UsiaMin) {
		return false
	}
	if filter.UsiaMaks != nil && (pemain.Usia == 0 || pemain.Usia > *filter.UsiaMaks) {
		return false
	}
	return true
}

// saringPemain mengembalikan pemain yang memenuhi filter.
func saringPemain(daftarPemain []Pemain, filter FilterPopulasi) []Pemain {
	hasil := make([]Pemain, 0, len(daftarPemain))
	for i := 0; i < len(daftarPemain); i++ {
		if lolosFilter(daftarPemain[i], filter) {
			hasil = append(hasil, daftarPemain[i])
		}
	}
	return hasil
}

// ambilSampel mengambil k pemain acak secara deterministik berdasarkan seed.
func ambilSampel(daftarPemain []Pemain, k int, seed int64) []Pemain {
	kumpulan := make([]Pemain, len(daftarPemain))
	copy(kumpulan, daftarPemain)
	pengacak := rand.New(rand.NewSource(seed))
	for i := 0; i < k; i++ {
		j := i + pengacak.Intn(len(kumpulan)-i)
		kumpulan[i], kumpulan[j] = kumpulan[j], kumpulan[i]
	}
	return urutkanPemainBerdasarkanID(kumpulan[:k])
}

// rapikanFilter merapikan filter teks dan menonaktifkan filter yang kosong.
func rapikanFilter(filter FilterPopulasi) FilterPopulasi {
	if filter.Posisi != nil {
		nilai := strings.TrimSpace(*filter.Posisi)
		if nilai == "" {
			filter.Posisi = nil
		} else {
			filter.Posisi = &nilai
		}
	}
	if filter.Klub != nil {
		nilai := strings.TrimSpace(*filter.Klub)
		if nilai == "" {
			filter.Klub = nil
		} else {
			filter.Klub = &nilai
		}
	}
	return filter
}

// jelaskanPopulasi membuat kalimat keterangan kriteria populasi.
func jelaskanPopulasi(populasi *Populasi) string {
	bagian := []string{}
	if populasi.Filter.Posisi != nil {
		bagian = append(bagian, "posisi = "+*populasi.Filter.Posisi)
	}
	if populasi.Filter.Klub != nil {
		bagian = append(bagian, "klub = "+*populasi.Filter.Klub)
	}
	if populasi.Filter.UsiaMin != nil {
		bagian = append(bagian, fmt.Sprintf("usia ≥ %d", *populasi.Filter.UsiaMin))
	}
	if populasi.Filter.UsiaMaks != nil {
		bagian = append(bagian, fmt.Sprintf("usia ≤ %d", *populasi.Filter.UsiaMaks))
	}
	teksFilter := "tanpa filter"
	if len(bagian) > 0 {
		teksFilter = "filter: " + strings.Join(bagian, ", ")
	}
	if populasi.Mode == modeSampel && populasi.UkuranSampel > populasi.Ukuran {
		return fmt.Sprintf("Seluruh %d pemain valid yang tersedia (%s), diminta %d", populasi.Ukuran, teksFilter, populasi.UkuranSampel)
	}
	if populasi.Mode == modeSampel {
		return fmt.Sprintf("Sampel %d dari %d pemain valid (%s), seed %d", populasi.Ukuran, populasi.UkuranSetelahFilter, teksFilter, populasi.Seed)
	}
	return fmt.Sprintf("Seluruh %d pemain valid (%s)", populasi.Ukuran, teksFilter)
}

// ==================== PEMBENTUKAN RANKING ====================

// urutkanRanking mengurutkan pemain berdasarkan Overall atau Potential secara descending.
func urutkanRanking(populasi []Pemain, pakaiOverall bool, aturanTieBreak int) []Pemain {
	urutan := mergeSortIndeks(len(populasi), func(a, b int) bool {
		ratingA := populasi[a].Potential
		ratingB := populasi[b].Potential
		if pakaiOverall {
			ratingA = populasi[a].Overall
			ratingB = populasi[b].Overall
		}
		if ratingA != ratingB {
			return ratingA > ratingB
		}
		if aturanTieBreak == tieBreakAlternatif {
			return populasi[a].ID > populasi[b].ID
		}
		return populasi[a].ID < populasi[b].ID
	})
	hasil := make([]Pemain, len(populasi))
	for i := 0; i < len(urutan); i++ {
		hasil[i] = populasi[urutan[i]]
	}
	return hasil
}

// ambilDaftarID mengubah ranking menjadi sequence Player ID.
func ambilDaftarID(ranking []Pemain) []int {
	sequence := make([]int, len(ranking))
	for i := 0; i < len(ranking); i++ {
		sequence[i] = ranking[i].ID
	}
	return sequence
}

// bentukRanking membuat ranking Overall dan Potential dari populasi yang sama.
func bentukRanking(populasi []Pemain, aturanTieBreak int) (PasanganRanking, string) {
	var pasangan PasanganRanking
	pasangan.RankingOverall = urutkanRanking(populasi, true, aturanTieBreak)
	pasangan.RankingPotential = urutkanRanking(populasi, false, aturanTieBreak)
	pasangan.X = ambilDaftarID(pasangan.RankingOverall)
	pasangan.Y = ambilDaftarID(pasangan.RankingPotential)
	return pasangan, cekInvariant(pasangan.X, pasangan.Y)
}

// hitungPemainSeri menghitung jumlah pemain yang rating-nya sama dengan pemain lain.
func hitungPemainSeri(populasi []Pemain, pakaiOverall bool) int {
	jumlahPerNilai := make(map[int]int)
	for i := 0; i < len(populasi); i++ {
		if pakaiOverall {
			jumlahPerNilai[populasi[i].Overall]++
		} else {
			jumlahPerNilai[populasi[i].Potential]++
		}
	}
	seri := 0
	for nilai := range jumlahPerNilai {
		if jumlahPerNilai[nilai] >= 2 {
			seri += jumlahPerNilai[nilai]
		}
	}
	return seri
}

// cekInvariant memastikan X dan Y berisi himpunan ID yang sama tanpa duplikat.
func cekInvariant(x, y []int) string {
	if len(x) != len(y) {
		return fmt.Sprintf("panjang sequence berbeda: %d vs %d", len(x), len(y))
	}

	idOverall := make(map[int]bool, len(x))
	for i := 0; i < len(x); i++ {
		if idOverall[x[i]] {
			return fmt.Sprintf("ID %d duplikat pada ranking Overall", x[i])
		}
		idOverall[x[i]] = true
	}

	idPotential := make(map[int]bool, len(y))
	for j := 0; j < len(y); j++ {
		if idPotential[y[j]] {
			return fmt.Sprintf("ID %d duplikat pada ranking Potential", y[j])
		}
		idPotential[y[j]] = true
		if !idOverall[y[j]] {
			return fmt.Sprintf("ID %d ada di ranking Potential tetapi tidak di ranking Overall", y[j])
		}
	}
	return ""
}

// ==================== PEMBANDING URUTAN ACAK ====================

// hitungJumlahTrial menentukan jumlah trial pembanding acak sesuai ukuran populasi.
func hitungJumlahTrial(n, diminta, trialMin int, anggaranSel int64) int {
	trial := diminta
	if anggaranSel > 0 && n > 0 {
		selPerTrial := int64(n) * int64(n)
		muat := int(anggaranSel / selPerTrial)
		if muat < trial {
			trial = muat
		}
	}
	if trial < trialMin {
		trial = trialMin
	}
	if trial > diminta {
		trial = diminta
	}
	return trial
}

// hitungPembanding menghitung panjang LCS X terhadap beberapa permutasi acak dari X.
func hitungPembanding(x []int, jumlahTrial int, seed int64) Pembanding {
	n := len(x)
	hasil := Pembanding{JumlahTrial: jumlahTrial, TrialDiminta: jumlahTrial, Seed: seed, DaftarPanjang: make([]int, 0, jumlahTrial)}
	if n == 0 || jumlahTrial <= 0 {
		return hasil
	}
	pengacak := rand.New(rand.NewSource(seed))
	acak := make([]int, n)
	total := 0

	for trial := 0; trial < jumlahTrial; trial++ {
		copy(acak, x)
		for i := n - 1; i > 0; i-- {
			j := pengacak.Intn(i + 1)
			acak[i], acak[j] = acak[j], acak[i]
		}

		panjang := panjangLCS(x, acak)
		hasil.DaftarPanjang = append(hasil.DaftarPanjang, panjang)
		total += panjang
		if trial == 0 || panjang < hasil.PanjangMin {
			hasil.PanjangMin = panjang
		}
		if panjang > hasil.PanjangMaks {
			hasil.PanjangMaks = panjang
		}
	}
	hasil.RataRataPanjang = float64(total) / float64(jumlahTrial)
	hasil.RataRataKemiripan = 100 * hasil.RataRataPanjang / float64(n)
	hasil.Teoretis = 2 * math.Sqrt(float64(n))
	return hasil
}

// ==================== BENCHMARK ====================

// buatPasanganSintetis membuat pasangan sequence sintetis sesuai pola benchmark.
func buatPasanganSintetis(pola string, n int, seed int64) ([]int, []int, string) {
	if n <= 0 {
		return nil, nil, "ukuran harus > 0"
	}
	pengacak := rand.New(rand.NewSource(seed))
	x := make([]int, n)
	for i := 0; i < n; i++ {
		x[i] = i + 1
	}
	y := salinDaftarAngka(x)

	if pola == polaHampirSama {
		jumlahTukar := n / 50
		if jumlahTukar < 1 {
			jumlahTukar = 1
		}
		for k := 0; k < jumlahTukar; k++ {
			i := pengacak.Intn(n)
			j := pengacak.Intn(n)
			y[i], y[j] = y[j], y[i]
		}
	} else if pola == polaAcak {
		pengacak.Shuffle(n, func(i, j int) {
			y[i], y[j] = y[j], y[i]
		})
	} else if pola == polaPerpindahBlok {
		jumlahBlok := 10
		if n < jumlahBlok {
			jumlahBlok = n
		}
		ukuranBlok := (n + jumlahBlok - 1) / jumlahBlok
		daftarBlok := [][]int{}
		for awal := 0; awal < n; awal += ukuranBlok {
			akhir := awal + ukuranBlok
			if akhir > n {
				akhir = n
			}
			daftarBlok = append(daftarBlok, x[awal:akhir])
		}
		pengacak.Shuffle(len(daftarBlok), func(i, j int) {
			daftarBlok[i], daftarBlok[j] = daftarBlok[j], daftarBlok[i]
		})
		y = y[:0]
		for b := 0; b < len(daftarBlok); b++ {
			y = append(y, daftarBlok[b]...)
		}
	} else {
		return nil, nil, fmt.Sprintf("pola %q tidak dikenal", pola)
	}
	return x, y, ""
}

// ukurKeduaAlgoritma mengukur waktu dan memori LCS iteratif dan rekursif untuk satu ukuran input.
func ukurKeduaAlgoritma(x, y []int, pengulangan int) (Pengukuran, string) {
	if pengulangan < 1 {
		pengulangan = 1
	}
	hasil := Pengukuran{N: len(x), M: len(y), Pengulangan: pengulangan}

	waktuIter, alokasiIter, ulangIter, hasilIter := jalankanBerulang(pengulangan, x, y, false)
	waktuRek, alokasiRek, ulangRek, hasilRek := jalankanBerulang(pengulangan, x, y, true)
	hasil.UlangPerSampelIteratif = ulangIter
	hasil.UlangPerSampelRekursif = ulangRek

	hasil.IteratifNs = median(waktuIter)
	hasil.IteratifMinNs = waktuIter[0]
	hasil.RekursifNs = median(waktuRek)
	hasil.RekursifMinNs = waktuRek[0]
	hasil.AlokasiIteratif = alokasiIter
	hasil.AlokasiRekursif = alokasiRek
	hasil.PanjangLCS = hasilIter.Panjang

	hasil.HasilSama = hasilIter.Panjang == hasilRek.Panjang
	alasanIter := validasiLCS(hasilIter, x, y)
	alasanRek := validasiLCS(hasilRek, x, y)
	hasil.Valid = hasil.HasilSama && alasanIter == "" && alasanRek == ""
	if !hasil.Valid {
		return hasil, fmt.Sprintf("verifikasi gagal untuk n=%d: hasil sama=%v, iteratif=%q, rekursif=%q",
			len(x), hasil.HasilSama, alasanIter, alasanRek)
	}

	if len(x) > 0 && len(y) > 0 {
		memo := lcsRekursifMemo(x, y)
		hasil.RasioSelRekursif = float64(hitungSelTerhitung(memo)) / float64(len(x)*len(y))
	}
	runtime.GC()
	return hasil, ""
}

// jalankanBerulang menjalankan satu algoritma LCS berulang kali dan mencatat waktu serta alokasinya.
func jalankanBerulang(pengulangan int, x, y []int, pakaiRekursif bool) ([]int64, uint64, int, HasilLCS) {
	var hasil HasilLCS

	ulangPerSampel := 1
	for {
		mulai := waktuSekarangNs()
		for i := 0; i < ulangPerSampel; i++ {
			hasil = jalankanSatuLCS(x, y, pakaiRekursif)
		}
		if waktuSekarangNs()-mulai >= durasiSampelMinNs || ulangPerSampel >= maksUlangDalamSampel {
			break
		}
		ulangPerSampel *= 2
	}

	runtime.GC()
	var memoriSebelum, memoriSesudah runtime.MemStats
	daftarWaktu := make([]int64, pengulangan)
	runtime.ReadMemStats(&memoriSebelum)
	for r := 0; r < pengulangan; r++ {
		mulai := waktuSekarangNs()
		for i := 0; i < ulangPerSampel; i++ {
			hasil = jalankanSatuLCS(x, y, pakaiRekursif)
		}
		daftarWaktu[r] = (waktuSekarangNs() - mulai) / int64(ulangPerSampel)
	}
	runtime.ReadMemStats(&memoriSesudah)
	insertionSortInt64(daftarWaktu)
	alokasiPerEksekusi := (memoriSesudah.TotalAlloc - memoriSebelum.TotalAlloc) / uint64(pengulangan*ulangPerSampel)
	return daftarWaktu, alokasiPerEksekusi, ulangPerSampel, hasil
}

// jalankanSatuLCS menjalankan LCS iteratif atau rekursif satu kali.
func jalankanSatuLCS(x, y []int, pakaiRekursif bool) HasilLCS {
	if pakaiRekursif {
		return lcsRekursif(x, y)
	}
	return lcsIteratif(x, y)
}

// median mengambil nilai tengah dari daftar terurut.
func median(terurut []int64) int64 {
	n := len(terurut)
	if n%2 == 1 {
		return terurut[n/2]
	}
	return (terurut[n/2-1] + terurut[n/2]) / 2
}

// bacaLingkungan mengumpulkan informasi lingkungan eksperimen.
func bacaLingkungan() Lingkungan {
	return Lingkungan{
		VersiGo:    runtime.Version(),
		OS:         runtime.GOOS,
		Arsitektur: runtime.GOARCH,
		JumlahCPU:  runtime.NumCPU(),
		ModelCPU:   bacaModelCPU(),
		Pewaktu: namaPewaktu() + " di sekitar pemanggilan algoritma (termasuk alokasi tabel DP/memo dan rekonstruksi); " +
			"satu sampel ≥ 1 ms, eksekusi singkat diulang di dalam sampel lalu dirata-rata",
		Statistik: "median dari beberapa pengulangan; alokasi heap = selisih runtime.MemStats.TotalAlloc per eksekusi (bukan puncak RAM, stack rekursi tidak termasuk)",
	}
}

// bacaModelCPU membaca nama model prosesor.
func bacaModelCPU() string {
	file, gagal := os.Open("/proc/cpuinfo")
	if gagal != nil {
		return strings.TrimSpace(os.Getenv("PROCESSOR_IDENTIFIER"))
	}
	defer file.Close()
	pemindai := bufio.NewScanner(file)
	for pemindai.Scan() {
		baris := pemindai.Text()
		if strings.HasPrefix(baris, "model name") {
			posisiTitikDua := strings.Index(baris, ":")
			if posisiTitikDua >= 0 {
				return strings.TrimSpace(baris[posisiTitikDua+1:])
			}
		}
	}
	return ""
}

// ==================== PERSIAPAN SERVER ====================

// SiapkanServer menyiapkan dataset, batas aplikasi, dan template HTML untuk server.
func SiapkanServer(ds *Dataset, pesanGagal string, batas Batas, folderWeb string) string {
	dataset = ds
	pesanGagalMuat = pesanGagal
	batasAplikasi = batas
	templateHalaman = make(map[string]*template.Template)
	folderStatic = filepath.Join(folderWeb, "static")
	antreanHitung = make(chan bool, 1)

	if folderWeb == "" {
		return ""
	}
	folderTemplate := filepath.Join(folderWeb, "templates")
	fungsiTemplate := template.FuncMap{"fmtInt": formatRibuan, "dict": buatDict}
	daftarHalaman := []string{"index", "analisis", "performance"}
	for i := 0; i < len(daftarHalaman); i++ {
		nama := daftarHalaman[i]
		tmpl, gagal := template.New("layout.html").Funcs(fungsiTemplate).ParseFiles(
			filepath.Join(folderTemplate, "layout.html"),
			filepath.Join(folderTemplate, "partials.html"),
			filepath.Join(folderTemplate, nama+".html"),
		)
		if gagal != nil {
			return fmt.Sprintf("gagal memuat template %s: %v", nama, gagal)
		}
		templateHalaman[nama] = tmpl
	}
	return ""
}

// Alihan memetakan alamat halaman lama ke halaman penggantinya.
type Alihan struct {
	Dari   string
	Ke     string
	Bagian string
}

// DaftarAlihan berisi daftar alamat halaman lama beserta tujuannya.
var DaftarAlihan = []Alihan{
	{Dari: "ranking", Ke: "analisis", Bagian: "ranking"},
	{Dari: "analysis", Ke: "analisis", Bagian: "lcs"},
	{Dari: "dp", Ke: "analisis", Bagian: "dp"},
	{Dari: "dataset", Ke: "", Bagian: ""},
}

// buatHandlerAlihan membuat handler redirect dari alamat lama ke halaman baru.
func buatHandlerAlihan(alihan Alihan) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tujuan := "/" + alihan.Ke
		if alihan.Bagian != "" {
			if r.URL.RawQuery != "" {
				tujuan += "?" + r.URL.RawQuery
			}
			tujuan += "#" + alihan.Bagian
		}
		http.Redirect(w, r, tujuan, http.StatusFound)
	}
}

// DaftarRute mendaftarkan semua rute halaman dan API.
func DaftarRute() http.Handler {
	rute := http.NewServeMux()
	rute.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir(folderStatic))))

	rute.HandleFunc("GET /{$}", buatHandlerHalaman("index", "Dashboard"))
	rute.HandleFunc("GET /analisis", buatHandlerHalaman("analisis", "Analisis"))
	rute.HandleFunc("GET /performance", buatHandlerHalaman("performance", "Performance Analysis"))

	for i := 0; i < len(DaftarAlihan); i++ {
		rute.HandleFunc("GET /"+DaftarAlihan[i].Dari, buatHandlerAlihan(DaftarAlihan[i]))
	}

	rute.HandleFunc("GET /api/dataset/summary", handleRingkasan)
	rute.HandleFunc("GET /api/dataset/filters", handleFilter)
	rute.HandleFunc("GET /api/config", handleKonfigurasi)
	rute.HandleFunc("POST /api/ranking/compare", handleBandingkanRanking)
	rute.HandleFunc("POST /api/lcs/dp-table", handleTabelDP)
	rute.HandleFunc("POST /api/benchmark", handleBenchmark)
	return catatRequest(rute)
}

// ==================== HALAMAN HTML ====================

// buatHandlerHalaman membuat handler untuk merender satu halaman HTML.
func buatHandlerHalaman(nama, judul string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data := DataHalaman{Judul: judul, Aktif: nama, Batas: batasAplikasi, PesanGagalMuat: pesanGagalMuat}
		if dataset != nil {
			ringkasan := HitungRingkasan(dataset)
			data.Ringkasan = &ringkasan
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		gagal := templateHalaman[nama].ExecuteTemplate(w, "layout.html", data)
		if gagal != nil {
			log.Printf("render %s: %v", nama, gagal)
		}
	}
}

// ==================== HTTP HANDLERS: DATASET ====================

// datasetSiap memeriksa apakah dataset sudah dimuat.
func datasetSiap(w http.ResponseWriter) bool {
	if dataset == nil {
		kirimPesanGagal(w, http.StatusServiceUnavailable, "dataset belum dimuat: "+pesanGagalMuat)
		return false
	}
	return true
}

// handleRingkasan mengirim ringkasan dataset (GET /api/dataset/summary).
func handleRingkasan(w http.ResponseWriter, r *http.Request) {
	if !datasetSiap(w) {
		return
	}
	kirimJSON(w, http.StatusOK, HitungRingkasan(dataset))
}

// handleFilter mengirim pilihan filter posisi, klub, dan usia (GET /api/dataset/filters).
func handleFilter(w http.ResponseWriter, r *http.Request) {
	if !datasetSiap(w) {
		return
	}
	respons := map[string]any{"positions": []PilihanFilter{}, "clubs": []PilihanFilter{}}
	if dataset.AdaPosisi {
		respons["positions"] = hitungPilihanFilter(true)
	}
	if dataset.AdaKlub {
		respons["clubs"] = hitungPilihanFilter(false)
	}
	if dataset.AdaUsia {
		usiaMin := 0
		usiaMaks := 0
		for i := 0; i < len(dataset.DaftarPemain); i++ {
			usia := dataset.DaftarPemain[i].Usia
			if usia == 0 {
				continue
			}
			if usiaMin == 0 || usia < usiaMin {
				usiaMin = usia
			}
			if usia > usiaMaks {
				usiaMaks = usia
			}
		}
		respons["age"] = map[string]int{"min": usiaMin, "max": usiaMaks}
	}
	respons["player_count"] = len(dataset.DaftarPemain)
	respons["limits"] = batasAplikasi
	kirimJSON(w, http.StatusOK, respons)
}

// hitungPilihanFilter menghitung jumlah pemain per posisi atau per klub.
func hitungPilihanFilter(pakaiPosisi bool) []PilihanFilter {
	jumlahPerNilai := make(map[string]int)
	for i := 0; i < len(dataset.DaftarPemain); i++ {
		nilai := dataset.DaftarPemain[i].Klub
		if pakaiPosisi {
			nilai = dataset.DaftarPemain[i].Posisi
		}
		if nilai != "" {
			jumlahPerNilai[nilai]++
		}
	}
	hasil := make([]PilihanFilter, 0, len(jumlahPerNilai))
	for nilai, jumlah := range jumlahPerNilai {
		hasil = append(hasil, PilihanFilter{Nilai: nilai, Jumlah: jumlah})
	}
	return urutkanPilihanFilter(hasil)
}

// handleKonfigurasi mengirim batas aplikasi dan daftar pola benchmark (GET /api/config).
func handleKonfigurasi(w http.ResponseWriter, r *http.Request) {
	kirimJSON(w, http.StatusOK, map[string]any{"limits": batasAplikasi, "patterns": daftarPola})
}

// ==================== HTTP HANDLERS: RANKING DAN LCS ====================

// ambilGiliran menunggu giliran untuk menjalankan komputasi berat.
func ambilGiliran(w http.ResponseWriter) bool {
	select {
	case antreanHitung <- true:
		return true
	case <-time.After(30 * time.Second):
		kirimPesanGagal(w, http.StatusTooManyRequests, "server sedang memproses analisis lain, coba lagi sebentar")
		return false
	}
}

// lepasGiliran melepas giliran komputasi berat.
func lepasGiliran() {
	<-antreanHitung
}

// handleBandingkanRanking membandingkan ranking Overall dan Potential dengan LCS (POST /api/ranking/compare).
func handleBandingkanRanking(w http.ResponseWriter, r *http.Request) {
	if !datasetSiap(w) {
		return
	}
	var permintaan PermintaanBandingkan
	pesanGagal := bacaJSON(w, r, &permintaan)
	if pesanGagal != "" {
		kirimPesanGagal(w, http.StatusBadRequest, pesanGagal)
		return
	}
	populasi, pesanGagal := bentukPopulasi(dataset.DaftarPemain, permintaan.Populasi, batasAplikasi.MaksPopulasi)
	if pesanGagal != "" {
		kirimPesanGagal(w, http.StatusBadRequest, pesanGagal)
		return
	}
	pasangan, pesanGagal := bentukRanking(populasi.DaftarPemain, tieBreakUtama)
	if pesanGagal != "" {
		kirimGagalInternal(w, "invariant populasi dilanggar: "+pesanGagal)
		return
	}
	if !ambilGiliran(w) {
		return
	}
	defer lepasGiliran()

	x := pasangan.X
	y := pasangan.Y
	iteratif := jalankanAlgoritma("Iteratif (Bottom-Up DP)", x, y, false)
	bebaskanMemori(len(x))
	rekursif := jalankanAlgoritma("Rekursif (Top-Down + Memoization)", x, y, true)
	bebaskanMemori(len(x))

	respons := ResponsBandingkan{
		Populasi:         populasi,
		UkuranPopulasi:   populasi.Ukuran,
		TieBreak:         teksTieBreakUtama,
		RankingOverall:   x,
		RankingPotential: y,
		Iteratif:         iteratif,
		Rekursif:         rekursif,
		PanjangLCS:       iteratif.Panjang,
		HasilSama:        iteratif.Panjang == rekursif.Panjang,
	}
	if populasi.Ukuran > 0 {
		respons.PersenKemiripan = 100 * float64(iteratif.Panjang) / float64(populasi.Ukuran)
	}
	respons.CatatanKemiripan = fmt.Sprintf(
		"%d dari %d pemain memiliki urutan yang sama di kedua ranking. "+
			"Ini bukan korelasi statistik dan bukan jumlah peringkat identik.",
		iteratif.Panjang, populasi.Ukuran)

	peringkatPotential := make(map[int]int, len(y))
	for i := 0; i < len(y); i++ {
		peringkatPotential[y[i]] = i + 1
	}
	masukLCS := make(map[int]bool, iteratif.Panjang)
	for i := 0; i < len(iteratif.IDLCS); i++ {
		masukLCS[iteratif.IDLCS[i]] = true
	}
	respons.DaftarPemain = make([]BarisPemain, len(pasangan.RankingOverall))
	for i := 0; i < len(pasangan.RankingOverall); i++ {
		pemain := pasangan.RankingOverall[i]
		respons.DaftarPemain[i] = BarisPemain{
			Pemain:             pemain,
			PeringkatOverall:   i + 1,
			PeringkatPotential: peringkatPotential[pemain.ID],
			MasukLCS:           masukLCS[pemain.ID],
		}
		if i+1 == peringkatPotential[pemain.ID] {
			respons.JumlahPeringkatSama++
		}
	}

	respons.Validasi = buatValidasi(len(x), iteratif, rekursif, respons.HasilSama)

	trialDiminta := batasAplikasi.TrialPembanding
	if trialDiminta <= 0 {
		trialDiminta = TrialPembandingDefault
	}
	jumlahTrial := hitungJumlahTrial(len(x), trialDiminta, trialPembandingMin, anggaranSelPembanding)
	pembanding := hitungPembanding(x, jumlahTrial, populasi.Seed)
	pembanding.TrialDiminta = trialDiminta
	respons.Pembanding = TampilanPembanding{Pembanding: pembanding}
	if pembanding.RataRataPanjang > 0 {
		respons.Pembanding.Rasio = float64(iteratif.Panjang) / pembanding.RataRataPanjang
	}

	respons.UjiTieBreak = ujiSensitivitasTieBreak(populasi.DaftarPemain, iteratif.Panjang)
	kirimJSON(w, http.StatusOK, respons)
}

// buatValidasi merangkum hasil pemeriksaan kedua algoritma LCS.
func buatValidasi(jumlahID int, iteratif, rekursif HasilAlgoritma, panjangSama bool) Validasi {
	validasi := Validasi{
		PopulasiSama:  true,
		PanjangSama:   panjangSama,
		IteratifValid: iteratif.Valid,
		RekursifValid: rekursif.Valid,
		SequenceSama:  samaPersis(iteratif.IDLCS, rekursif.IDLCS),
	}
	validasi.DaftarPesan = append(validasi.DaftarPesan, fmt.Sprintf("Kedua ranking berisi %d Player ID yang sama tanpa duplikat.", jumlahID))
	if validasi.PanjangSama {
		validasi.DaftarPesan = append(validasi.DaftarPesan, fmt.Sprintf("Panjang LCS iteratif dan rekursif sama (%d).", iteratif.Panjang))
	} else {
		validasi.DaftarPesan = append(validasi.DaftarPesan, fmt.Sprintf("PERINGATAN: panjang LCS berbeda (iteratif %d, rekursif %d).", iteratif.Panjang, rekursif.Panjang))
	}
	keduaHasil := []HasilAlgoritma{iteratif, rekursif}
	for i := 0; i < len(keduaHasil); i++ {
		if keduaHasil[i].Valid {
			validasi.DaftarPesan = append(validasi.DaftarPesan, keduaHasil[i].Nama+": hasil adalah subsequence dari kedua ranking.")
		} else {
			validasi.DaftarPesan = append(validasi.DaftarPesan, keduaHasil[i].Nama+": "+keduaHasil[i].PesanGagal)
		}
	}
	if validasi.SequenceSama {
		validasi.DaftarPesan = append(validasi.DaftarPesan, "Sequence LCS kedua metode identik.")
	} else {
		validasi.DaftarPesan = append(validasi.DaftarPesan, "Sequence LCS berbeda, tetapi sama-sama valid dan sama panjang.")
	}
	return validasi
}

// ujiSensitivitasTieBreak menghitung panjang LCS dengan aturan tie-breaker alternatif.
func ujiSensitivitasTieBreak(populasi []Pemain, panjangUtama int) *UjiSensitivitas {
	alternatif, pesanGagal := bentukRanking(populasi, tieBreakAlternatif)
	if pesanGagal != "" {
		return nil
	}
	panjangAlternatif := panjangLCS(alternatif.X, alternatif.Y)
	hasil := &UjiSensitivitas{
		AturanUtama:       teksTieBreakUtama,
		AturanAlternatif:  teksTieBreakAlternatif,
		PanjangUtama:      panjangUtama,
		PanjangAlternatif: panjangAlternatif,
		Selisih:           panjangAlternatif - panjangUtama,
		SeriOverall:       hitungPemainSeri(populasi, true),
		SeriPotential:     hitungPemainSeri(populasi, false),
	}
	n := len(populasi)
	if n > 0 {
		hasil.KemiripanUtama = 100 * float64(panjangUtama) / float64(n)
		hasil.KemiripanAlternatif = 100 * float64(panjangAlternatif) / float64(n)
	}
	return hasil
}

// jalankanAlgoritma menjalankan satu algoritma LCS, mencatat waktunya, dan memvalidasi hasilnya.
func jalankanAlgoritma(nama string, x, y []int, pakaiRekursif bool) HasilAlgoritma {
	mulai := waktuSekarangNs()
	hasil := jalankanSatuLCS(x, y, pakaiRekursif)
	lamaNs := waktuSekarangNs() - mulai

	keluaran := HasilAlgoritma{Nama: nama, IDLCS: hasil.Urutan, Panjang: hasil.Panjang, WaktuNs: lamaNs, Valid: true}
	if keluaran.IDLCS == nil {
		keluaran.IDLCS = []int{}
	}
	alasan := validasiLCS(hasil, x, y)
	if alasan != "" {
		keluaran.Valid = false
		keluaran.PesanGagal = alasan
	}
	return keluaran
}

// bebaskanMemori menjalankan garbage collector setelah komputasi besar.
func bebaskanMemori(n int) {
	if n >= 2000 {
		runtime.GC()
	}
}

// handleTabelDP mengirim tabel DP, tabel memo, dan jalur backtracking (POST /api/lcs/dp-table).
func handleTabelDP(w http.ResponseWriter, r *http.Request) {
	if !datasetSiap(w) {
		return
	}
	var permintaan PermintaanBandingkan
	pesanGagal := bacaJSON(w, r, &permintaan)
	if pesanGagal != "" {
		kirimPesanGagal(w, http.StatusBadRequest, pesanGagal)
		return
	}
	populasi, pesanGagal := bentukPopulasi(dataset.DaftarPemain, permintaan.Populasi, 0)
	if pesanGagal != "" {
		kirimPesanGagal(w, http.StatusBadRequest, pesanGagal)
		return
	}
	daftarPemain := populasi.DaftarPemain
	if len(daftarPemain) > batasAplikasi.MaksDP {
		daftarPemain = ambilSampel(daftarPemain, batasAplikasi.MaksDP, populasi.Seed)
	}
	pasangan, pesanGagal := bentukRanking(daftarPemain, tieBreakUtama)
	if pesanGagal != "" {
		kirimGagalInternal(w, pesanGagal)
		return
	}
	x := pasangan.X
	y := pasangan.Y
	tabel := lcsIteratifTabel(x, y)
	memo := lcsRekursifMemo(x, y)
	urutan, jalur := rekonstruksiLCS(tabel, x, y)

	respons := ResponsDP{
		Populasi:    populasi,
		Tabel:       ubahKeTabel2D(tabel),
		Memo:        ubahKeTabel2D(memo),
		Jalur:       jalur,
		IDLCS:       urutan,
		PanjangLCS:  int(nilaiSel(tabel, len(x), len(y))),
		TotalSel:    len(x) * len(y),
		SelDihitung: hitungSelTerhitung(memo),
	}
	for i := 0; i < len(pasangan.RankingOverall); i++ {
		pemain := pasangan.RankingOverall[i]
		respons.X = append(respons.X, PemainDP{ID: pemain.ID, Nama: pemain.Nama, Rating: pemain.Overall})
	}
	for i := 0; i < len(pasangan.RankingPotential); i++ {
		pemain := pasangan.RankingPotential[i]
		respons.Y = append(respons.Y, PemainDP{ID: pemain.ID, Nama: pemain.Nama, Rating: pemain.Potential})
	}
	kirimJSON(w, http.StatusOK, respons)
}

// ubahKeTabel2D mengubah TabelDP menjadi slice dua dimensi.
func ubahKeTabel2D(tabel TabelDP) [][]int32 {
	hasil := make([][]int32, tabel.JumlahBaris)
	for i := 0; i < tabel.JumlahBaris; i++ {
		hasil[i] = make([]int32, tabel.JumlahKolom)
		copy(hasil[i], tabel.Isi[i*tabel.JumlahKolom:(i+1)*tabel.JumlahKolom])
	}
	return hasil
}

// ==================== HTTP HANDLERS: BENCHMARK ====================

// handleBenchmark mengukur performa LCS iteratif dan rekursif (POST /api/benchmark).
func handleBenchmark(w http.ResponseWriter, r *http.Request) {
	var permintaan PermintaanBenchmark
	pesanGagal := bacaJSON(w, r, &permintaan)
	if pesanGagal != "" {
		kirimPesanGagal(w, http.StatusBadRequest, pesanGagal)
		return
	}
	if permintaan.Pola == "" {
		permintaan.Pola = polaDataset
	}
	keteranganPola, polaDikenal := daftarPola[permintaan.Pola]
	if !polaDikenal {
		kirimPesanGagal(w, http.StatusBadRequest, fmt.Sprintf("pola %q tidak dikenal", permintaan.Pola))
		return
	}
	if permintaan.Pola == polaDataset && dataset == nil {
		kirimPesanGagal(w, http.StatusServiceUnavailable, "dataset belum dimuat")
		return
	}
	if permintaan.Pengulangan < 1 || permintaan.Pengulangan > batasAplikasi.MaksPengulangan {
		kirimPesanGagal(w, http.StatusBadRequest, fmt.Sprintf("repetitions harus 1–%d", batasAplikasi.MaksPengulangan))
		return
	}
	if len(permintaan.DaftarUkuran) == 0 || len(permintaan.DaftarUkuran) > batasAplikasi.MaksJumlahUkuran {
		kirimPesanGagal(w, http.StatusBadRequest, fmt.Sprintf("jumlah ukuran input harus 1–%d", batasAplikasi.MaksJumlahUkuran))
		return
	}

	daftarUkuran := salinDaftarAngka(permintaan.DaftarUkuran)
	insertionSortInt(daftarUkuran)
	for i := 0; i < len(daftarUkuran); i++ {
		n := daftarUkuran[i]
		if n <= 0 {
			kirimPesanGagal(w, http.StatusBadRequest, "ukuran input harus lebih dari 0")
			return
		}
		if n > batasAplikasi.MaksUkuranBenchmark {
			kirimPesanGagal(w, http.StatusBadRequest, fmt.Sprintf("ukuran %d melebihi batas benchmark %d", n, batasAplikasi.MaksUkuranBenchmark))
			return
		}
		if permintaan.Pola == polaDataset && n > len(dataset.DaftarPemain) {
			kirimPesanGagal(w, http.StatusBadRequest, fmt.Sprintf("ukuran %d melebihi jumlah pemain valid (%d)", n, len(dataset.DaftarPemain)))
			return
		}
		if i > 0 && daftarUkuran[i-1] == n {
			kirimPesanGagal(w, http.StatusBadRequest, fmt.Sprintf("ukuran %d ditulis lebih dari sekali", n))
			return
		}
	}

	if !ambilGiliran(w) {
		return
	}
	defer lepasGiliran()

	mulai := time.Now()
	respons := ResponsBenchmark{
		Pola:           permintaan.Pola,
		KeteranganPola: keteranganPola,
		Seed:           permintaan.Seed,
		Pengulangan:    permintaan.Pengulangan,
		Lingkungan:     bacaLingkungan(),
	}
	for i := 0; i < len(daftarUkuran); i++ {
		n := daftarUkuran[i]
		var x, y []int
		if permintaan.Pola == polaDataset {
			konfigurasi := KonfigurasiPopulasi{Mode: modeSampel, UkuranSampel: n, Seed: permintaan.Seed}
			populasi, pesanGagal := bentukPopulasi(dataset.DaftarPemain, konfigurasi, 0)
			if pesanGagal != "" {
				kirimPesanGagal(w, http.StatusBadRequest, pesanGagal)
				return
			}
			pasangan, pesanGagal := bentukRanking(populasi.DaftarPemain, tieBreakUtama)
			if pesanGagal != "" {
				kirimGagalInternal(w, pesanGagal)
				return
			}
			x = pasangan.X
			y = pasangan.Y
		} else {
			xSintetis, ySintetis, pesanGagal := buatPasanganSintetis(permintaan.Pola, n, permintaan.Seed)
			if pesanGagal != "" {
				kirimGagalInternal(w, pesanGagal)
				return
			}
			x = xSintetis
			y = ySintetis
		}
		pengukuran, pesanGagal := ukurKeduaAlgoritma(x, y, permintaan.Pengulangan)
		if pesanGagal != "" {
			kirimGagalInternal(w, pesanGagal)
			return
		}
		respons.DaftarPengukuran = append(respons.DaftarPengukuran, pengukuran)
	}
	respons.TotalMs = time.Since(mulai).Milliseconds()
	kirimJSON(w, http.StatusOK, respons)
}

// ==================== FUNCTION BANTU HTTP ====================

// kirimJSON mengirim response dalam format JSON.
func kirimJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	gagal := json.NewEncoder(w).Encode(payload)
	if gagal != nil {
		log.Printf("gagal menulis response JSON: %v", gagal)
	}
}

// kirimPesanGagal mengirim pesan kesalahan dalam format JSON.
func kirimPesanGagal(w http.ResponseWriter, status int, pesan string) {
	kirimJSON(w, status, pesanGagalJSON{Pesan: pesan})
}

// kirimGagalInternal mencatat dan mengirim kesalahan internal server (500).
func kirimGagalInternal(w http.ResponseWriter, pesan string) {
	log.Printf("error internal: %s", pesan)
	kirimPesanGagal(w, http.StatusInternalServerError, pesan)
}

// bacaJSON membaca body request JSON ke variabel tujuan.
func bacaJSON(w http.ResponseWriter, r *http.Request, tujuan any) string {
	r.Body = http.MaxBytesReader(w, r.Body, maksUkuranBody)
	pembaca := json.NewDecoder(r.Body)
	pembaca.DisallowUnknownFields()
	gagal := pembaca.Decode(tujuan)
	if gagal == io.EOF {
		return "body request kosong"
	}
	if gagal != nil {
		return "JSON request tidak valid: " + gagal.Error()
	}
	return ""
}

// catatRequest mencatat setiap request ke log server.
func catatRequest(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mulai := time.Now()
		handler.ServeHTTP(w, r)
		if !strings.HasPrefix(r.URL.Path, "/static/") {
			log.Printf("%s %s (%v)", r.Method, r.URL.Path, time.Since(mulai).Round(time.Millisecond))
		}
	})
}

// buatDict membuat map dari pasangan key/value untuk template.
func buatDict(pasangan ...any) map[string]any {
	if len(pasangan)%2 != 0 {
		panic("dict membutuhkan pasangan key/value")
	}
	hasil := make(map[string]any, len(pasangan)/2)
	for i := 0; i < len(pasangan); i += 2 {
		kunci, berupaTeks := pasangan[i].(string)
		if !berupaTeks {
			panic("key dict harus string")
		}
		hasil[kunci] = pasangan[i+1]
	}
	return hasil
}

// formatRibuan memformat bilangan dengan pemisah ribuan titik.
func formatRibuan(n int) string {
	teks := strconv.Itoa(n)
	negatif := n < 0
	if negatif {
		teks = teks[1:]
	}
	hasil := []byte{}
	for i := 0; i < len(teks); i++ {
		if i > 0 && (len(teks)-i)%3 == 0 {
			hasil = append(hasil, '.')
		}
		hasil = append(hasil, teks[i])
	}
	if negatif {
		return "-" + string(hasil)
	}
	return string(hasil)
}
