# FIFA 23 LCS Analyzer

Dokumen ini merupakan rancangan teknis dan panduan implementasi website **FIFA 23 LCS Analyzer**, yaitu aplikasi untuk membandingkan urutan peringkat pemain berdasarkan atribut **Overall** dan **Potential** menggunakan algoritma **Longest Common Subsequence (LCS)**.

> **Dataset utama:** [FIFA Player Stats Database – Kaggle (BryanB)](https://www.kaggle.com/datasets/bryanb/fifa-player-stats-database/data?select=FIFA23_official_data.csv). File yang digunakan khusus edisi FIFA 23, yaitu `FIFA23_official_data.csv`. Nama file lokal proyek adalah `FIFA23_official_data.csv` dan lokasi yang diharapkan adalah `dataset/raw/FIFA23_official_data.csv`.
>
> **Metode utama:** *Same Population Ranking Comparison*. Kedua ranking harus dibentuk dari kelompok pemain yang sama. Pemain diurutkan secara terpisah berdasarkan Overall dan Potential, kemudian dua sequence Player ID dibandingkan menggunakan LCS.

---

## 1. Ringkasan Proyek

### 1.1 Tujuan

Aplikasi memuat data pemain FIFA 23, membentuk dua urutan peringkat dari populasi pemain yang sama, lalu membandingkannya menggunakan dua implementasi LCS:

1. **Iteratif (Bottom-Up Dynamic Programming)**.
2. **Rekursif (Top-Down Dynamic Programming dengan Memoization)**.

Aplikasi menampilkan ranking Overall, ranking Potential, panjang LCS, salah satu sequence LCS yang valid, ringkasan kesamaan urutan, serta perbandingan waktu eksekusi kedua implementasi.

### 1.2 Topik dan Permasalahan

**Topik Tugas Besar:**

> Membandingkan urutan peringkat pemain berdasarkan Overall dan Potential menggunakan LCS.

Setiap pemain memiliki nilai Overall dan Potential. Dua ranking dibuat dari kumpulan pemain yang sama: ranking pertama diurutkan berdasarkan Overall, sedangkan ranking kedua diurutkan berdasarkan Potential. LCS digunakan untuk mencari subsequence terpanjang berisi identitas pemain yang urutannya relatif sama pada kedua ranking.

LCS pada proyek ini mengukur **kesamaan urutan relatif**, bukan korelasi statistik antara nilai Overall dan Potential, bukan kesamaan nilai rating, dan bukan penilaian langsung terhadap kualitas pemain.

### 1.3 Istilah Utama

| Istilah | Arti dalam proyek |
|---|---|
| Populasi | Kelompok pemain yang sama dan memenuhi kriteria analisis |
| Ranking Overall | Urutan pemain berdasarkan Overall dari nilai tertinggi ke terendah |
| Ranking Potential | Urutan pemain berdasarkan Potential dari nilai tertinggi ke terendah |
| Sequence | Rangkaian Player ID sesuai urutan ranking |
| LCS | Subsequence terpanjang yang muncul pada kedua sequence dengan urutan relatif yang sama |
| Same Population | Kedua ranking dibentuk dari anggota populasi yang identik |
| Top-N terpisah | Dua kelompok Top-N dipilih secara independen dari atribut masing-masing; bukan metode utama proyek |

### 1.4 Metode Same Population

Metode utama proyek adalah **Same Population**, dengan aturan:

1. Muat dan validasi seluruh data pemain FIFA 23.
2. Tentukan satu populasi analisis berdasarkan kriteria yang sama, tanpa memilih anggota berdasarkan Overall atau Potential.
3. Gunakan anggota populasi tersebut untuk kedua ranking.
4. Urutkan salinan populasi pertama berdasarkan Overall descending.
5. Urutkan salinan populasi kedua berdasarkan Potential descending.
6. Bentuk sequence dari Player ID masing-masing ranking.
7. Jalankan LCS pada kedua sequence.

Jika tidak ada filter atau sampling, populasi adalah seluruh pemain valid dalam dataset. Jika ukuran populasi dibatasi karena pertimbangan memori, subset harus dipilih **sekali** dari populasi valid dengan metode deterministik yang tidak menggunakan Overall atau Potential, lalu subset yang sama digunakan untuk kedua ranking. Catat ukuran subset, kriteria, dan seed sampling di hasil analisis.

**Jangan** mengambil Top-N Overall dan Top-N Potential secara terpisah untuk mode Same Population. Cara tersebut mengubah keanggotaan kedua kelompok dan membuat hasil LCS mengukur gabungan kesamaan anggota serta kesamaan urutan.

### 1.5 Tie-Breaking Ranking

Untuk memastikan hasil pengurutan deterministik:

- Ranking Overall: Overall descending, kemudian ID ascending jika nilai Overall sama.
- Ranking Potential: Potential descending, kemudian ID ascending jika nilai Potential sama.

Aturan ID ascending adalah aturan teknis untuk menentukan urutan ketika rating sama. Aturan ini harus disebutkan dalam laporan karena pemain dengan nilai rating identik tidak memiliki perbedaan nilai pada atribut tersebut.

---

## 2. Dataset dan Validasi Data

### 2.1 Sumber Dataset

| Informasi | Keterangan |
|---|---|
| Nama dataset | FIFA Player Stats Database |
| Platform | Kaggle |
| Pembuat/akun | `bryanb` |
| Edisi yang digunakan | FIFA 23 saja |
| File sumber | `FIFA23_official_data.csv` |
| Lokasi file lokal | `dataset/raw/FIFA23_official_data.csv` |
| Tautan | https://www.kaggle.com/datasets/bryanb/fifa-player-stats-database/data?select=FIFA23_official_data.csv |

Jangan mencampurkan file FIFA 17, FIFA 18, FIFA 19, FIFA 20, FIFA 21, atau FIFA 22. Proyek ini hanya menggunakan file FIFA 23 yang ditentukan.

### 2.2 Hasil Pemeriksaan File yang Diunggah

Ringkasan berikut berasal dari pemeriksaan file `FIFA23_official_data.csv` yang diberikan dalam percakapan ini. Loader tetap harus menjalankan validasi ulang terhadap file yang benar-benar berada di repository.

| Pemeriksaan | Hasil pemeriksaan |
|---|---:|
| Jumlah baris pemain | 17.660 |
| Jumlah kolom | 29 |
| Jumlah ID unik | 17.660 |
| Missing value pada kolom utama (`ID`, `Name`, `Overall`, `Potential`) | 0 |
| Rentang Overall | 43–91 |
| Rentang Potential | 42–95 |
| Duplikasi ID | Tidak ditemukan |

Angka di atas merupakan hasil pemeriksaan file yang diunggah pada saat penyusunan dokumen. Jika file diganti atau diperbarui, jalankan pemeriksaan ulang dan sesuaikan angka dokumentasi.

### 2.3 Kolom Dataset yang Digunakan

| Kolom | Keterangan | Penggunaan |
|---|---|---|
| `ID` | Identitas pemain | Kunci unik dan elemen sequence |
| `Name` | Nama pemain | Label yang ditampilkan pada website |
| `Overall` | Rating keseluruhan | Dasar pengurutan ranking pertama |
| `Potential` | Rating potensi | Dasar pengurutan ranking kedua |
| `Club` | Klub pemain, jika tersedia pada file | Metadata/filter opsional |
| `Position` | Posisi pemain, jika tersedia pada file | Metadata/filter opsional |
| `Age` | Usia pemain, jika tersedia pada file | Metadata/filter opsional |

Kolom opsional hanya boleh digunakan setelah loader memastikan kolom tersebut benar-benar tersedia pada header file. Kolom inti yang wajib tersedia adalah `ID`, `Name`, `Overall`, dan `Potential`.

### 2.4 Validasi Dataset saat Loading

Saat aplikasi memuat CSV, lakukan pemeriksaan berikut:

1. File dapat dibuka dan header CSV dapat dibaca.
2. Kolom wajib `ID`, `Name`, `Overall`, dan `Potential` tersedia.
3. `ID` dapat diparsing sebagai identitas pemain dan tidak kosong.
4. `ID` tidak duplikat. Jika ada duplikasi, tampilkan error atau laporan data; jangan memilih salah satu baris diam-diam.
5. `Name` tidak kosong untuk data pemain yang akan ditampilkan.
6. `Overall` dan `Potential` dapat diparsing sebagai bilangan bulat dalam rentang rating yang masuk akal.
7. Baris yang tidak valid dilaporkan dengan nomor baris dan alasan. Jangan menghapus data tidak valid secara diam-diam.
8. Jumlah baris yang dibaca, jumlah pemain valid, jumlah ID unik, dan jumlah baris yang ditolak ditampilkan pada ringkasan dataset.

Gunakan `encoding/csv` dari Go Standard Library. Jika file memiliki BOM UTF-8, tangani BOM pada header. Jangan mengasumsikan encoding sebelum memeriksa file aktual.

### 2.5 Penyimpanan Dataset di Proyek

File CSV tidak dimasukkan ke dalam file Markdown. README hanya mendokumentasikan sumber dan cara penggunaan dataset. File CSV yang sesungguhnya disimpan di folder proyek:

```text
fifa23-lcs-analyzer/
└── dataset/
    ├── raw/
    │   └── FIFA23_official_data.csv
    ├── processed/
    └── README.md
```

Langkah memasukkan data:

1. Unduh hanya `FIFA23_official_data.csv` dari halaman Kaggle yang ditautkan pada bagian 2.1.
2. Simpan file di `dataset/raw/`.
3. Pastikan nama file persis sama dengan konfigurasi aplikasi.
4. Jangan mengedit nilai pemain secara manual.
5. Jalankan validasi loader sebelum membentuk ranking.
6. File hasil preprocessing, jika memang diperlukan, disimpan di `dataset/processed/` dan tidak menimpa file sumber.

### 2.6 Definisi Populasi Analisis

Populasi adalah himpunan pemain valid setelah validasi dataset dan penerapan kriteria filter yang dipilih pengguna.

Contoh:

- Tanpa filter: seluruh pemain valid FIFA 23.
- Filter posisi: hanya pemain pada posisi tertentu, apabila kolom posisi tersedia dan nilainya sudah dinormalisasi.
- Filter klub: hanya pemain dari klub tertentu, apabila kolom klub tersedia.
- Filter usia: hanya pemain dalam rentang usia tertentu, apabila kolom usia tersedia.

Filter diterapkan **satu kali sebelum proses pengurutan**. Hasil populasi yang sama kemudian disalin untuk membentuk ranking Overall dan Potential.

Jika pengguna memilih ukuran sampel `N`, sistem mengambil `N` pemain dari populasi valid menggunakan sampling deterministik dengan seed yang dicatat. Pemilihan sampel tidak boleh memakai nilai Overall atau Potential sebagai kriteria. Sampel yang sama digunakan untuk kedua ranking.

Mode default yang disarankan adalah populasi valid yang sama dengan ukuran analisis yang dibatasi sesuai kemampuan perangkat. Penggunaan seluruh 17.660 pemain dapat diaktifkan hanya setelah uji kelayakan memori dan waktu.

---

## 3. Ruang Lingkup Fitur

### 3.1 Fitur Utama

| Fitur | Deskripsi | Prioritas |
|---|---|---|
| Dataset overview | Menampilkan nama file, jumlah pemain, kolom, dan status validasi | Wajib |
| Populasi analysis | Menentukan populasi sama melalui filter/sampling yang tidak bergantung pada Overall/Potential | Wajib |
| Ranking Overall | Mengurutkan populasi berdasarkan Overall descending dan ID ascending sebagai tie-breaker | Wajib |
| Ranking Potential | Mengurutkan populasi yang sama berdasarkan Potential descending dan ID ascending sebagai tie-breaker | Wajib |
| Sequence generator | Membentuk sequence dari Player ID kedua ranking | Wajib |
| LCS iteratif | Menghitung LCS menggunakan Bottom-Up DP | Wajib |
| LCS rekursif | Menghitung LCS menggunakan Top-Down DP dengan memoization | Wajib |
| Rekonstruksi LCS | Menghasilkan salah satu subsequence LCS yang valid | Wajib |
| Result validation | Memastikan panjang LCS kedua metode sama dan hasil merupakan subsequence valid | Wajib |
| Similarity summary | Menampilkan `LCS length / population size × 100%` dengan label interpretasi yang tepat | Wajib |
| Benchmark | Membandingkan waktu eksekusi kedua algoritma pada input identik | Wajib |
| Grafik benchmark | Menampilkan waktu eksekusi terhadap ukuran input | Wajib |
| Ranking table | Menampilkan ranking Overall dan Potential | Wajib |
| DP visualization | Menampilkan tabel DP untuk ukuran input kecil | Opsional tetapi disarankan |
| Export result | Mengunduh ringkasan ranking/LCS/benchmark ke CSV | Opsional |

### 3.2 Di Luar Ruang Lingkup Awal

- Prediksi performa pemain di dunia nyata.
- Mengukur korelasi statistik Overall dan Potential.
- Menentukan pemain terbaik secara objektif dari hasil LCS.
- Mengubah LCS menjadi algoritma LIS sebagai algoritma utama tugas.
- Sistem akun dan autentikasi pengguna.
- Database relasional, kecuali nantinya benar-benar diperlukan.
- Frontend framework besar seperti React atau Next.js.
- Membandingkan beberapa edisi FIFA dalam satu eksperimen. Dataset proyek hanya FIFA 23.

---

## 4. Teknologi

| Bagian | Teknologi | Kegunaan |
|---|---|---|
| Bahasa utama | Go (Golang) | Algoritma, backend, data processing, benchmark |
| HTTP server | `net/http` | Routing dan penanganan request |
| Template | `html/template` | Merender halaman HTML dari Go |
| Data pertukaran | JSON | Komunikasi frontend-backend |
| Data pemain | CSV dan `encoding/csv` | Membaca dataset FIFA 23 |
| Frontend | HTML, CSS, JavaScript | Tampilan dan interaksi |
| Grafik | Chart.js | Grafik waktu eksekusi |
| Pengujian | `testing` | Unit test dan benchmark Go |

**Keputusan implementasi:** gunakan Go Standard Library terlebih dahulu. Framework backend tambahan tidak diperlukan untuk ruang lingkup aplikasi ini.

Dokumentasi resmi:

- Go: <https://go.dev/doc/>
- Go `net/http`: <https://pkg.go.dev/net/http>
- Go `html/template`: <https://pkg.go.dev/html/template>
- Go `encoding/csv`: <https://pkg.go.dev/encoding/csv>
- Go `testing`: <https://pkg.go.dev/testing>
- Chart.js: <https://www.chartjs.org/docs/latest/>

---

## 5. Arsitektur Aplikasi

Aplikasi menggunakan arsitektur sederhana. Frontend mengirim request HTTP ke backend Go. Backend membaca dataset, membentuk populasi dan ranking, menjalankan algoritma LCS, melakukan validasi hasil, lalu mengirim response JSON.

```text
┌────────────────────────────────────────────────────────┐
│                       FRONTEND                         │
│               HTML + CSS + JavaScript                  │
│ Dataset overview | Filter | Ranking | LCS | Benchmark  │
└──────────────────────────┬─────────────────────────────┘
                           │ HTTP / JSON
┌──────────────────────────▼─────────────────────────────┐
│                       BACKEND GO                       │
│                                                        │
│  HTTP Handler                                          │
│      │                                                 │
│      ▼                                                 │
│  Input validation                                      │
│      │                                                 │
│      ▼                                                 │
│  Dataset Loader ──► Player records                     │
│      │                                                 │
│      ▼                                                 │
│  Population Builder (satu populasi bersama)             │
│      │                                                 │
│      ├───────────────┬────────────────┐                │
│      ▼               ▼                │                │
│  Sort Overall    Sort Potential       │                │
│      │               │                │                │
│      ▼               ▼                │                │
│  Sequence X      Sequence Y           │                │
│      └───────────────┬────────────────┘                │
│                      ▼                                 │
│                LCS Engine                              │
│          ┌───────────┴───────────┐                     │
│          ▼                       ▼                     │
│    Iterative LCS          Recursive LCS                │
│    Bottom-Up DP            Top-Down + Memo             │
│          └───────────┬───────────┘                     │
│                      ▼                                 │
│             Result Validation                          │
│                      ▼                                 │
│                  Benchmark                             │
└──────────────────────┬─────────────────────────────────┘
                       │
┌──────────────────────▼─────────────────────────────────┐
│                     OUTPUT                             │
│ Rankings | Sequence LCS | Similarity | Runtime | Chart │
└────────────────────────────────────────────────────────┘
```

### 5.1 Prinsip Pemisahan Tanggung Jawab

Seluruh backend berada di satu package `internal/tubes`, tetapi tanggung jawabnya tetap dipisah per bagian (ditandai komentar `// ==================== JUDUL ====================`) dan per file:

- Bagian **dataset** hanya mengurus pembacaan, validasi, dan representasi data pemain (`Pemain`, `Dataset`, `Ringkasan`).
- Bagian **populasi** mengurus pembentukan kelompok pemain yang sama untuk dua ranking (`bentukPopulasi`, `ambilSampel`).
- Bagian **ranking** mengurutkan kelompok yang sama berdasarkan Overall dan Potential (`bentukRanking`, `cekInvariant`).
- File `lcs_iteratif.go`, `lcs_rekursif.go`, dan `lcs.go` hanya mengurus perhitungan LCS, rekonstruksi, dan validasi hasil.
- Bagian **pembanding dan benchmark** hanya mengurus patokan urutan acak dan pengukuran performa.
- Bagian **HTTP handler** menerima request, memvalidasi input, dan mengirim response JSON.
- `cmd/server`, `cmd/wasm`, dan `cmd/staticgen` hanya menyiapkan aplikasi untuk tiap cara jalan; logika backend tidak diduplikasi.
- Frontend hanya mengurus interaksi dan penyajian hasil.

Algoritma dapat diuji melalui unit test (`tubes_test.go`) tanpa menjalankan website.

---

## 6. Struktur Folder

Backend ada di package `internal/tubes` (gaya `tubes.go`). Algoritma LCS dipisah per file; pengukur waktu khusus Windows dipisah karena tidak bisa dikompilasi di Linux/browser.

```text
fifa23-lcs-analyzer/
├── cmd/
│   ├── server/main.go        # web server lokal / Render
│   ├── wasm/main.go          # WebAssembly untuk GitHub Pages
│   └── staticgen/main.go     # pembuat situs statis ke docs/
│
├── internal/
│   └── tubes/
│       ├── tubes.go          # dataset, populasi, ranking, benchmark, HTTP
│       ├── lcs_iteratif.go   # LCS iteratif (bottom-up)
│       ├── lcs_rekursif.go   # LCS rekursif (top-down + memoisasi)
│       ├── lcs.go            # tabel DP, rekonstruksi, validasi (dipakai bersama)
│       ├── sorting.go        # insertion sort dan merge sort buatan sendiri
│       ├── waktu_windows.go  # QueryPerformanceCounter (Windows)
│       ├── waktu_lainnya.go  # time.Now (Linux, Mac, browser)
│       └── tubes_test.go     # semua unit test dan benchmark Go
│
├── templates/
│   ├── layout.html           # kerangka: navigasi, footer, script bersama
│   ├── partials.html         # form populasi bersama
│   ├── index.html            # Dashboard
│   ├── analisis.html         # Analisis: card Ranking, Analisis LCS, Tabel DP
│   └── performance.html      # Performa (benchmark)
│
├── static/
│   ├── css/
│   │   └── style.css         # tema gelap + design token
│   ├── js/
│   │   ├── app.js            # utilitas bersama (API, format, penyimpanan browser)
│   │   ├── nav.js            # animasi pill navigasi/tab
│   │   ├── dropdown.js       # dropdown kustom untuk <select> dan datalist
│   │   ├── analisis.js       # form populasi + perpindahan card
│   │   ├── ranking.js        # card Ranking
│   │   ├── lcs.js            # card Analisis LCS
│   │   ├── dp.js             # card Tabel DP
│   │   ├── benchmark.js      # halaman Performa + grafik
│   │   └── wasm-worker.js    # Web Worker WebAssembly (GitHub Pages)
│   └── vendor/
│       └── chart.js
│
├── dataset/
│   ├── raw/
│   │   └── FIFA23_official_data.csv
│   ├── processed/
│   └── README.md
│
├── docs/                     # hasil build GitHub Pages + DESIGN.md
├── Dockerfile                # image deploy (Render)
├── render.yaml
├── go.mod
└── README.md
```

Bagian di dalam package `tubes` (ditandai komentar `// ==================== JUDUL ====================`):

| Bagian | Tanggung jawab |
|---|---|
| Konstanta, variabel global, tipe data | Model pemain, populasi, tabel DP, request/response API |
| Sorting manual (`sorting.go`) | Insertion sort (daftar kecil) dan merge sort (data pemain), pengganti `import "sort"` |
| Pembacaan dataset CSV, ringkasan | Membaca dan memvalidasi CSV, menghitung ringkasan |
| Pembentukan populasi | Populasi yang sama dan sampling deterministik |
| Pembentukan ranking | Mengurutkan pemain berdasarkan Overall dan Potential, cek invariant |
| Algoritma LCS (`lcs_iteratif.go`, `lcs_rekursif.go`, `lcs.go`) | LCS iteratif, LCS rekursif + memoisasi, rekonstruksi, validasi |
| Pembanding acak, benchmark | Panjang LCS urutan acak, pengukuran runtime dan memori |
| Persiapan server, HTTP handlers | Template HTML, routing, dan API JSON |
| `cmd/*/main.go` | Inisialisasi aplikasi, tanpa logika backend |

---

## 7. Model Data dan Pembentukan Ranking

### 7.1 Model Pemain

Model yang dipakai (`internal/tubes/tubes.go`):

```go
type Pemain struct {
	ID        int    `json:"id"`
	Nama      string `json:"name"`
	Overall   int    `json:"overall"`
	Potential int    `json:"potential"`

	// Metadata opsional jika kolom tersedia dan tervalidasi.
	Klub   string `json:"club,omitempty"`
	Posisi string `json:"position,omitempty"`
	Usia   int    `json:"age,omitempty"`
}
```

Field metadata opsional dapat disesuaikan dengan header file CSV yang sebenarnya. Kolom inti yang wajib digunakan adalah ID, Name, Overall, dan Potential.

### 7.2 Pembentukan Same Population

Misalkan `P` adalah kumpulan pemain valid setelah filter diterapkan.

```text
P = valid players after shared filters

X = copy(P), sorted by Overall descending, ID ascending
Y = copy(P), sorted by Potential descending, ID ascending

Sequence X = [player.ID for player in X]
Sequence Y = [player.ID for player in Y]
```

Invariant yang wajib dipenuhi:

1. `len(X) == len(Y)`.
2. Set ID pada X sama persis dengan set ID pada Y.
3. Tidak ada ID duplikat dalam X maupun Y.
4. Setiap ID pada X dan Y berasal dari populasi P yang sama.
5. Pengurutan hanya berbeda pada atribut utama: Overall atau Potential; aturan tie-breaker tetap sama.

### 7.3 Aturan Pengurutan

Ranking Overall:

```text
1. Overall descending
2. ID ascending jika Overall sama
```

Ranking Potential:

```text
1. Potential descending
2. ID ascending jika Potential sama
```

Jangan menggunakan `Name` sebagai identitas sequence karena nama tidak selalu unik. Gunakan `ID` sebagai kunci pemain.

### 7.4 Contoh Pembentukan Sequence

Contoh berikut hanya ilustrasi, bukan data yang diklaim berasal dari CSV:

| ID | Name | Overall | Potential |
|---|---|---:|---:|
| 101 | Player A | 91 | 95 |
| 102 | Player B | 89 | 90 |
| 103 | Player C | 87 | 93 |
| 104 | Player D | 85 | 88 |
| 105 | Player E | 83 | 91 |

Ranking Overall:

```text
101, 102, 103, 104, 105
```

Ranking Potential:

```text
101, 103, 105, 102, 104
```

Kedua sequence kemudian dibandingkan menggunakan LCS. Contoh tersebut menunjukkan bahwa elemen sequence adalah ID pemain, bukan nilai rating.

### 7.5 Pemilihan Populasi dan Ukuran Analisis

Aplikasi dapat menyediakan opsi:

- Seluruh pemain valid (jika sumber daya perangkat mencukupi).
- Filter berdasarkan metadata yang tervalidasi, misalnya posisi, klub, atau rentang usia.
- Sampel deterministik berukuran N dari populasi yang telah difilter, dengan seed yang dicatat.

Semua filter dan sampling diterapkan **sebelum** ranking Overall dan Potential dibuat. Dengan demikian, kedua ranking selalu berasal dari anggota yang sama.

Jangan menyediakan pilihan `Top-N Overall` dan `Top-N Potential` sebagai metode utama Same Population. Jika fitur Top-N terpisah disediakan sebagai eksplorasi tambahan, beri label yang jelas dan jelaskan bahwa interpretasinya berbeda.

---

## 8. Desain Algoritma LCS

Misalkan:

- `X` adalah sequence Player ID berdasarkan ranking Overall, panjang `n`.
- `Y` adalah sequence Player ID berdasarkan ranking Potential, panjang `m`.
- `DP[i][j]` adalah panjang LCS antara `i` elemen pertama X dan `j` elemen pertama Y.

### 8.1 Relasi Dynamic Programming

Kondisi dasar:

```text
DP[i][0] = 0
DP[0][j] = 0
```

Jika ID pemain pada kedua prefix sama:

```text
DP[i][j] = 1 + DP[i-1][j-1]
```

Jika berbeda:

```text
DP[i][j] = max(DP[i-1][j], DP[i][j-1])
```

Kompleksitas waktu terburuk kedua pendekatan dengan DP/memoization penuh adalah `O(n × m)`. Kompleksitas ruang tabel penuh adalah `O(n × m)`, belum termasuk overhead stack rekursif pada pendekatan rekursif.

### 8.2 Algoritma 1 — Iteratif (Bottom-Up)

**Cara kerja:**

1. Buat tabel DP berukuran `(n+1) × (m+1)`.
2. Inisialisasi baris dan kolom pertama dengan nol.
3. Iterasi `i` dari 1 sampai `n`.
4. Untuk setiap `i`, iterasi `j` dari 1 sampai `m`.
5. Bandingkan `X[i-1]` dan `Y[j-1]`.
6. Terapkan relasi DP.
7. Panjang LCS berada pada `DP[n][m]`.
8. Lakukan backtracking untuk memperoleh salah satu sequence LCS.

Pseudocode:

```text
LCS_ITERATIVE(X, Y):
    n = length(X)
    m = length(Y)
    buat DP berukuran (n+1) x (m+1), isi nol

    for i = 1 sampai n:
        for j = 1 sampai m:
            if X[i-1] == Y[j-1]:
                DP[i][j] = 1 + DP[i-1][j-1]
            else:
                DP[i][j] = max(DP[i-1][j], DP[i][j-1])

    kembalikan DP dan DP[n][m]
```

### 8.3 Algoritma 2 — Rekursif (Top-Down dengan Memoization)

**Cara kerja:**

1. Mulai dari subpermasalahan `LCS(n, m)`.
2. Jika `i == 0` atau `j == 0`, kembalikan nol.
3. Jika hasil `memo[i][j]` sudah tersedia, gunakan hasil tersebut.
4. Jika `X[i-1] == Y[j-1]`, hitung `1 + LCS(i-1, j-1)`.
5. Jika berbeda, hitung maksimum dari `LCS(i-1, j)` dan `LCS(i, j-1)`.
6. Simpan hasil ke `memo[i][j]` sebelum mengembalikannya.
7. Gunakan memoization untuk rekonstruksi salah satu LCS yang valid.

Pseudocode:

```text
LCS_RECURSIVE(i, j):
    if i == 0 atau j == 0:
        return 0

    if memo[i][j] sudah dihitung:
        return memo[i][j]

    if X[i-1] == Y[j-1]:
        memo[i][j] = 1 + LCS_RECURSIVE(i-1, j-1)
    else:
        memo[i][j] = max(
            LCS_RECURSIVE(i-1, j),
            LCS_RECURSIVE(i, j-1)
        )

    return memo[i][j]
```

**Catatan implementasi:** nilai nol yang sah harus dapat dibedakan dari kondisi memo yang belum dihitung. Gunakan sentinel seperti `-1` pada tabel integer yang diinisialisasi secara khusus, atau gunakan struktur penanda terpisah.

### 8.4 Rekonstruksi Sequence LCS

Nilai `DP[n][m]` hanya menunjukkan panjang LCS. Aplikasi juga harus mengembalikan salah satu sequence Player ID yang valid.

Untuk tabel DP:

1. Mulai dari `i = n`, `j = m`.
2. Jika `X[i-1] == Y[j-1]`, masukkan ID tersebut ke hasil sementara, lalu bergerak diagonal (`i--`, `j--`).
3. Jika berbeda, bergerak ke sel atas atau kiri yang memiliki nilai DP lebih besar.
4. Jika nilai atas dan kiri sama, gunakan aturan tie-breaking yang konsisten, misalnya memilih sel atas.
5. Balik hasil sementara karena penelusuran berjalan dari belakang.

Untuk pendekatan rekursif, gunakan memoization untuk melakukan rekonstruksi dengan prinsip yang sama. Tetapkan aturan tie-breaking yang sama agar hasil kedua implementasi konsisten bila memungkinkan.

**Validasi penting:** dapat terdapat lebih dari satu LCS dengan panjang maksimum yang sama. Pengujian harus memastikan hasil merupakan subsequence dari X dan Y serta panjangnya sama dengan nilai LCS maksimum. Jangan hanya mengharuskan string hasil kedua algoritma selalu identik jika aturan tie-breaking belum disamakan.

### 8.5 Contoh Input dan Hasil

Contoh ini hanya ilustrasi algoritma, bukan klaim hasil dari dataset:

```text
Ranking Overall:   [101, 102, 103, 104, 105]
Ranking Potential: [101, 103, 105, 102, 104]

Salah satu LCS:    [101, 102, 104]
Panjang LCS:       3
```

Kedua algoritma harus menghasilkan panjang LCS yang sama dan sequence yang valid.

### 8.6 Interpretasi Similarity

Untuk dua sequence dengan anggota yang sama dan panjang `N`, aplikasi dapat menampilkan ringkasan:

```text
LCS Similarity = (LCS Length / N) × 100%
```

Nilai ini adalah **proporsi panjang subsequence bersama terhadap jumlah pemain populasi**, bukan korelasi statistik, bukan persentase pemain dengan peringkat identik, dan bukan ukuran langsung kualitas pemain.

---

## 9. Kebutuhan Memori dan Batas Ukuran Input

Jika kedua sequence memiliki panjang N, tabel DP penuh memiliki `(N+1) × (N+1)` sel.

Untuk populasi 17.660 pemain, tabel memiliki sekitar 311,9 juta sel (menggunakan dimensi `N × N` sebagai pendekatan). Dengan `int` 64-bit, nilai tabel saja memerlukan sekitar 2,5 GB dalam satuan desimal, belum termasuk overhead slice, objek, data pemain, dan stack.

| Ukuran N | Perkiraan sel DP (`N × N`) |
|---:|---:|
| 100 | 10.000 |
| 250 | 62.500 |
| 500 | 250.000 |
| 1.000 | 1.000.000 |
| 2.000 | 4.000.000 |
| 5.000 | 25.000.000 |
| 10.000 | 100.000.000 |
| 17.660 | 311.875.600 |

Catatan:

- Angka di atas menghitung sel utama `N × N`; implementasi tabel sebenarnya menggunakan `(N+1) × (N+1)`.
- Dua algoritma sebaiknya dijalankan dan diukur secara terpisah, bukan menyimpan dua tabel besar secara bersamaan.
- Uji ukuran input secara bertahap dan catat penggunaan memori aktual.
- Jangan menganggap seluruh 17.660 pemain pasti dapat diproses pada semua perangkat.
- Tetapkan batas maksimum aplikasi setelah pengujian pada perangkat pengembangan.
- Visualisasi seluruh matriks DP tidak layak untuk ukuran besar; tampilkan tabel hanya untuk input kecil.

Karena tugas membandingkan dua implementasi LCS, jangan mengganti algoritma utama dengan LIS atau pendekatan lain. Jika hubungan matematis LCS dan LIS dibahas, posisikan sebagai catatan teori/pengembangan lanjutan, bukan pengganti implementasi yang diminta.

---

## 10. Desain API Backend

### 10.1 `GET /`

Mengembalikan halaman utama dari `templates/index.html`.

### 10.2 `GET /api/dataset/summary`

Mengembalikan ringkasan dataset, misalnya nama file, jumlah baris, jumlah pemain valid, kolom inti, serta status validasi.

Contoh response konseptual:

```json
{
  "dataset": "FIFA 23 Official Data",
  "file": "FIFA23_official_data.csv",
  "player_count": 17660,
  "valid": true,
  "required_columns": ["ID", "Name", "Overall", "Potential"]
}
```

Angka response harus berasal dari hasil loader saat aplikasi berjalan, bukan hardcode.

### 10.3 `GET /api/dataset/filters`

Mengembalikan pilihan filter yang benar-benar tersedia pada file, misalnya daftar posisi atau klub jika kolom terkait telah divalidasi. Jangan mengirim filter yang tidak didukung dataset.

### 10.4 `POST /api/ranking/compare`

Membentuk satu populasi, mengurutkannya berdasarkan Overall dan Potential, lalu menjalankan kedua implementasi LCS.

Contoh request konseptual:

```json
{
  "population": {
    "mode": "all_valid",
    "sample_size": 500,
    "seed": 42,
    "filters": {
      "position": null,
      "club": null
    }
  }
}
```

`sample_size` dan filter bersifat opsional sesuai implementasi. Jika mode `all_valid` digunakan, semua pemain valid menjadi populasi. Jika sampling digunakan, seed dan ukuran sampel harus dicatat. Filter hanya boleh menggunakan kolom yang tersedia dan divalidasi.

Contoh response konseptual:

```json
{
  "population_size": 500,
  "ranking_overall": [101, 102, 103],
  "ranking_potential": [101, 103, 102],
  "iterative": {
    "lcs_ids": [101, 102],
    "length": 2
  },
  "recursive": {
    "lcs_ids": [101, 102],
    "length": 2
  },
  "similarity_percent": 0.4,
  "results_match": true
}
```

Nilai pada contoh JSON hanya ilustrasi format. Response aktual juga memuat `population` (mode, ukuran, seed, filter, kriteria), `tie_break`, `players` (baris pemain dengan `rank_overall`, `rank_potential`, `in_lcs`), `lcs_length`, `similarity_note`, `same_rank_count`, `validation`, `baseline` (pembanding urutan acak), dan `tie_sensitivity` (uji tie-breaker). `similarity_percent` dikirim dalam persen (0–100).

### 10.5 `POST /api/benchmark`

Menerima daftar ukuran input dan konfigurasi pengulangan, lalu menjalankan benchmark kedua algoritma pada pasangan sequence yang identik.

Contoh request konseptual:

```json
{
  "sizes": [10, 20, 50, 100, 200, 500, 1000],
  "repetitions": 10,
  "seed": 42
}
```

Contoh response konseptual:

```json
{
  "measurements": [
    {
      "n": 100,
      "m": 100,
      "iterative_ns": 0,
      "recursive_memo_ns": 0
    }
  ]
}
```

Nilai `0` di atas adalah placeholder format, bukan hasil benchmark. Benchmark harus menggunakan data aktual.

Request juga menerima `pattern`: `dataset` (sampel FIFA 23, ranking Overall vs Potential), `near_identical`, `random`, atau `block_moves`.

### 10.6 `POST /api/lcs/dp-table`

Menerima request yang sama dengan `POST /api/ranking/compare`. Bila populasi lebih besar dari batas `-max-dp` (default 15), diambil cuplikan deterministik berukuran 15 dari populasi yang sama (seed sama). Response berisi `x`, `y` (pemain beserta rating), `table` (tabel DP iteratif), `memo` (memo rekursif, −1 = state tidak pernah dihitung), `path` (jalur backtracking), `lcs_ids`, `lcs_length`, `total_cells`, dan `recursive_computed_cells`.

### 10.7 `GET /api/config`

Mengembalikan batas aman yang sedang berlaku (`limits`: `max_population`, `max_benchmark_n`, `max_benchmark_sizes`, `max_repetitions`, `max_dp`, `baseline_trials`) dan daftar pola benchmark (`patterns`). Frontend membaca batas dari sini sehingga angka di UI selalu sama dengan yang diperiksa backend.

### 10.8 Validasi API

- Validasi ukuran populasi terhadap batas aman aplikasi.
- Tolak ukuran nol atau negatif.
- Pastikan sampel tidak melebihi jumlah pemain valid setelah filter.
- Pastikan kedua ranking dibentuk dari populasi dan ID yang sama.
- Jangan menerima daftar Player ID arbitrer dari browser sebagai sumber kebenaran populasi tanpa validasi backend.
- Berikan pesan error yang jelas untuk file tidak ditemukan, CSV tidak valid, filter tidak dikenal, atau ukuran input melebihi batas.
- Jangan menjalankan benchmark ukuran besar melalui request normal tanpa batas waktu dan batas memori.

---

## 11. Desain Halaman Website dan UI

### 11.1 Arah Visual dan Identitas UI

Arah visual website adalah **football player analytics dashboard** bertema **gelap**: latar hampir hitam dengan gradasi lembut dan pola kisi tipis, kartu abu gelap berradius besar, serta satu aksen **lime** untuk identitas aplikasi, aksi utama, dan elemen yang termasuk LCS. Tema gelap dipilih agar angka, sequence Player ID, tabel DP, dan grafik menonjol.

Warna data dipakai konsisten di seluruh halaman: **sage** untuk ranking Overall, **pasir** untuk ranking Potential, dan **lime** untuk LCS.

Prinsip desain:

- Utamakan keterbacaan data dibanding dekorasi.
- Gunakan kartu (`.card`) untuk memisahkan area konten; panel di dalam kartu memakai permukaan sedikit lebih terang.
- Gunakan warna Overall dan Potential secara konsisten pada seluruh halaman.
- Gunakan lime untuk menyorot Player ID yang termasuk salah satu LCS.
- Jangan menyampaikan informasi hanya melalui warna; sertakan label atau teks. Pada grafik, seri rekursif juga dibedakan dengan garis putus-putus dan penanda segitiga.
- Animasi dibatasi pada "pill meluncur" di navigasi, tab metrik grafik, dan pilihan card Analisis (`nav.js`). Tanpa JavaScript, item aktif tetap terlihat lewat CSS biasa.

### 11.2 Palet Warna Utama

| Peran | Nama token | Hex | Penggunaan |
|---|---|---|---|
| Latar halaman | `--color-background` | `#0F0F0F` | Latar keseluruhan (ditambah `--bg-gradient` dan `--bg-hatch`) |
| Permukaan/kartu | `--color-surface` | `#1E1E1E` | Kartu utama |
| Panel dalam kartu | `--color-surface-strong` | `#262626` | Panel di dalam kartu |
| Tabel/input | `--color-surface-solid` | `#171717` | Tabel dan kolom input |
| Dropdown/tooltip | `--color-surface-raised` | `#2A2A2A` | Panel dropdown, tooltip grafik |
| Teks utama | `--color-text` | `#F4F4F1` | Judul, isi, angka |
| Teks sekunder | `--color-muted` | `#9B9B95` | Deskripsi dan metadata |
| Teks samar | `--color-faint` | `#64645F` | Placeholder, keterangan kecil |
| Border | `--color-border` | `#2C2C2C` | Garis tabel dan kartu |
| Aksen / aksi utama | `--color-lime` | `#C9F25B` | Tombol utama, link, navigasi aktif |
| Aksen hover | `--color-lime-strong` | `#B6E040` | Hover tombol utama |
| Teks di atas lime | `--color-ink` | `#111111` | Teks pada tombol/badge lime |
| Overall | `--color-overall` | `#9CCFAE` | Label/ranking Overall (sage) |
| Potential | `--color-potential` | `#EFC685` | Label/ranking Potential (pasir) |
| LCS highlight | `--color-lcs` | `#C9F25B` | Pemain yang termasuk LCS |
| Success | `--color-success` | `#C9F25B` | Validasi hasil berhasil |
| Warning | `--color-warning` | `#F0B15A` | Peringatan ukuran input |
| Error | `--color-error` | `#F07A6E` | Error validasi/proses |

Setiap warna data dan status juga punya versi transparan (`--tint-overall`, `--tint-potential`, `--tint-lcs`, `--tint-success`, `--tint-warning`, `--tint-error`) untuk latar badge dan sorotan baris.

### 11.3 Warna dan Gaya Grafik

| Elemen | Warna | Penggunaan |
|---|---|---|
| Seri Iteratif | `--color-iterative` `#C9F25B` | Garis utuh + penanda lingkaran |
| Seri Rekursif + Memoization | `--color-recursive` `#EFA35E` | Garis putus-putus + penanda segitiga |
| Teks sumbu | `--chart-muted` `#9B9B95` | Label sumbu dan legenda |
| Kisi | `--chart-grid` `#2A2A2A` | Garis kisi grafik |
| Garis bantu kursor | `--chart-crosshair` | Crosshair saat hover |

Warna seri dibaca `benchmark.js` langsung dari CSS sehingga hanya ada satu sumber warna. Legenda berbentuk tombol (pill) yang bisa menyembunyikan/menampilkan seri. Jangan mengandalkan warna saja untuk membedakan informasi.

### 11.4 Tipografi dan Bentuk Komponen

- Font utama: `Inter` jika tersedia; fallback `system-ui`, `-apple-system`, `BlinkMacSystemFont`, `"Segoe UI"`, dan `sans-serif`.
- Angka, Player ID, dan kode memakai font monospace (`ui-monospace`, `SFMono-Regular`, `Menlo`, `Consolas`).
- Judul halaman: tegas dan ringkas; label kecil di atas judul memakai gaya *eyebrow*.
- Radius kartu: `26px` (`--radius-card`).
- Tombol dan pilihan segmen berbentuk pill (`--radius-control: 999px`); kolom input `14px` (`--radius-input`).
- Bayangan kartu lembut (`--shadow-card`) agar kartu terpisah dari latar gelap.
- Dropdown kustom (`dropdown.js`) menggantikan tampilan `<select>` dan datalist; tinggi panel diatur lewat `--dd-visible` (default 5 item terlihat).

### 11.5 Design Tokens CSS

Cuplikan token utama dari `static/css/style.css`:

```css
:root {
  --color-ink: #111111;
  --color-background: #0F0F0F;
  --color-surface: #1E1E1E;
  --color-surface-strong: #262626;
  --color-surface-solid: #171717;
  --color-surface-raised: #2A2A2A;
  --color-text: #F4F4F1;
  --color-muted: #9B9B95;
  --color-faint: #64645F;
  --color-border: #2C2C2C;
  --color-border-strong: #3A3A3A;

  --color-lime: #C9F25B;
  --color-lime-strong: #B6E040;

  --color-overall: #9CCFAE;
  --color-potential: #EFC685;
  --color-lcs: #C9F25B;

  --color-success: #C9F25B;
  --color-warning: #F0B15A;
  --color-error: #F07A6E;

  --color-iterative: #C9F25B;
  --color-recursive: #EFA35E;

  --radius-card: 26px;
  --radius-control: 999px;
  --radius-input: 14px;
  --shadow-card: 0 10px 30px rgba(0, 0, 0, 0.28);

  color-scheme: dark;
}
```

### 11.6 Halaman Dashboard (`/`)

Menampilkan:

- Judul utama dan penjelasan singkat dua implementasi LCS, dengan tombol **Mulai Analisis**.
- Cincin **LCS Similarity analisis terakhir** dan metrik dataset: pemain valid, rentang Overall, rentang Potential (dihitung dari CSV saat server berjalan, bukan hardcode).
- Alur kerja yang bisa diklik: Ranking → Analisis LCS → Tabel DP → Performa.
- Kartu ringkasan dataset: pemain valid (dari jumlah baris dibaca), status validasi dan jumlah baris ditolak, rentang Overall, rentang Potential.
- Kartu **Cara kerja** (empat langkah).
- Kartu **Analisis terakhir** (disimpan di browser) dengan tombol untuk membuka kembali analisis dengan filter yang sama.
- Penjelasan arti LCS Similarity (bukan korelasi, bukan persentase peringkat identik).

Halaman Dataset terpisah tidak dipakai lagi: ringkasan pentingnya ada di Dashboard, dan detail lengkap (ID unik, daftar kolom, baris ditolak, peringatan) tersedia lewat `GET /api/dataset/summary`.

### 11.7 Halaman Analisis (`/analisis`)

Satu halaman dengan satu **form populasi** (`partials.html`) dan tiga card yang dipilih lewat tab: Ranking, Analisis LCS, Tabel DP. Satu kali submit mengisi ketiganya; berpindah card tidak menghitung ulang. Tab menampilkan jumlah ringkas (mis. ukuran populasi, panjang LCS).

Form populasi:

- Mode: seluruh pemain valid atau sampel deterministik berukuran N dengan seed.
- Filter metadata yang tervalidasi: posisi, klub (termasuk opsi "Semua klub"), usia minimum dan maksimum.
- Batas ukuran dibaca dari konfigurasi runtime. Bila pemain yang cocok lebih sedikit dari N, semuanya dipakai dan bilah **Show Result** menjelaskan jumlah yang tampil beserta alasannya.

### 11.8 Card Ranking (`/analisis#ranking`)

- Kartu statistik: ukuran populasi, panjang LCS, LCS Similarity, dan jumlah peringkat identik (info tambahan).
- Tabel ranking Overall (Overall ↓, ID ↑) dan ranking Potential (Potential ↓, ID ↑) dari populasi yang sama.
- Pencarian nama/ID, filter "hanya pemain yang termasuk LCS", paginasi, dan export CSV.

### 11.9 Card Analisis LCS (`/analisis#lcs`)

- Similarity dengan meter, panjang sequence X (n) dan Y (m), panjang LCS iteratif dan rekursif, serta waktu eksekusi keduanya.
- Relasi DP yang dipakai beserta definisi X, Y, n, m.
- **Pembanding urutan acak** (rata-rata, min, maks, rasio, perkiraan teoretis 2√N).
- **Uji sensitivitas tie-breaker** (Player ID menurun) sebagai eksperimen terpisah.
- Checklist **validasi hasil**: populasi sama, panjang sama, kedua hasil valid sebagai subsequence, sequence identik.
- Sequence X, sequence Y, LCS iteratif, LCS rekursif, dan tabel pemain dalam LCS dengan export CSV.

### 11.10 Card Tabel DP (`/analisis#dp`)

Menampilkan tabel DP iteratif atau memo rekursif (pilihan radio) beserta jalur backtracking, legenda sel (sel −1 = tidak pernah dihitung oleh rekursif), LCS hasil rekonstruksi, dan relasi DP. Ukuran maksimum yang digambar 15 pemain (`-max-dp`); populasi yang lebih besar ditampilkan sebagai cuplikan 15 pemain dari populasi yang sama, dengan pemberitahuan di atas tabel.

### 11.11 Halaman Performa (`/performance`)

Menampilkan:

- Form benchmark: daftar ukuran n, jumlah pengulangan, seed, dan pola input (`dataset`, `near_identical`, `random`, `block_moves`). Batas maksimum ditampilkan sesuai konfigurasi yang berjalan.
- Tiga kartu ringkasan: seberapa cepat iteratif dibanding rekursif, waktu per state potensial (n ≥ 100), dan alokasi heap per eksekusi.
- Grafik Chart.js dengan empat metrik yang bisa dipilih: **Waktu (ms)** (median), **Operasi Dasar** (jumlah state yang dihitung), **Waktu per state**, **Alokasi heap**, serta tombol **Unduh PNG**. Sumbu X memakai jarak yang sama antar ukuran n (bukan skala linear), sehingga kemiringan garis tidak bisa dibaca langsung sebagai laju pertumbuhan. Titik di bawah resolusi timer tidak digambar sebagai 0.
- Tabel hasil dengan export CSV.
- **Kondisi eksperimen**: versi Go, sistem operasi, arsitektur, CPU, pola input, seed, dan jumlah pengulangan. Detail pewaktu dan batas server tidak ditampilkan di web; lihat bagian 20.1 dan 20.3.
- **Kompleksitas teoretis** iteratif, rekursif + memo, rekonstruksi, dan sorting (persiapan).

---

## 12. Rencana Benchmark dan Analisis Kompleksitas

### 12.1 Kompleksitas Teoretis

| Implementasi | Kompleksitas waktu terburuk | Kompleksitas ruang |
|---|---:|---:|
| Iteratif Bottom-Up | `O(n × m)` | `O(n × m)` |
| Rekursif Top-Down + Memoization | `O(n × m)` | `O(n × m)` |

Kompleksitas ruang mencakup tabel DP/memoization penuh. Pendekatan rekursif juga memiliki overhead stack pemanggilan fungsi.

### 12.2 Ukuran Input Awal

Mulai dari ukuran kecil dan tingkatkan bertahap:

```text
10, 20, 50, 100, 200, 500, 1.000
```

Ukuran lebih besar seperti 2.000, 5.000, dan 10.000 hanya dijalankan setelah uji kelayakan memori dan stack. Pengujian seluruh 17.660 pemain tidak boleh dijanjikan sebelum diuji pada perangkat yang digunakan.

### 12.3 Sumber Input Benchmark

Pisahkan dua jenis eksperimen:

1. **Studi kasus dataset:** gunakan ranking Overall dan Potential dari populasi FIFA 23 yang sama.
2. **Eksperimen ukuran input:** gunakan pasangan permutasi Player ID yang disiapkan secara deterministik untuk ukuran yang meningkat. Bila mengambil sampel dari dataset, gunakan satu sampel ID yang sama untuk membentuk kedua ranking dan catat seed-nya.

Benchmark bertujuan mengukur kedua implementasi pada input yang sama. Jangan menggunakan Top-N Overall dan Top-N Potential yang berbeda untuk mengklaim pengujian Same Population.

### 12.4 Variasi Data Uji

Gunakan beberapa bentuk pasangan sequence:

- Dua ranking yang hampir sama.
- Dua ranking dengan banyak perubahan urutan.
- Ranking dengan beberapa blok elemen yang berpindah posisi.
- Permutasi deterministik dengan seed berbeda.

Karena sequence ranking merupakan permutasi ID unik dari populasi yang sama, generator benchmark harus mempertahankan sifat tersebut. Untuk unit test LCS umum, boleh gunakan sequence kecil dengan elemen berulang sebagai pengujian tambahan.

### 12.5 Prosedur Pengukuran

1. Muat CSV dan bentuk populasi sebelum timer algoritma dimulai.
2. Siapkan sequence X dan Y sebelum timer dimulai.
3. Pastikan kedua algoritma menerima pasangan sequence identik.
4. Ukur waktu algoritma termasuk alokasi struktur DP/memoization yang memang menjadi bagian implementasi.
5. Jangan memasukkan waktu parsing CSV, sorting ranking, HTTP, atau render grafik ke waktu LCS.
6. Gunakan beberapa pengulangan dan laporkan median atau statistik ringkasan yang dipilih.
7. Catat versi Go, sistem operasi, spesifikasi perangkat, ukuran input, seed, dan kondisi eksperimen.
8. Verifikasi panjang dan validitas LCS sebelum menerima hasil waktu.
9. Jalankan iteratif dan rekursif secara terpisah untuk menghindari dua matriks besar tersimpan bersamaan.

Gunakan `go test -bench` untuk benchmark Go yang terstandar. Jangan menjalankan ukuran besar tanpa batas memori/waktu.

---

## 13. Pengujian dan Kriteria Penerimaan

### 13.1 Unit Test Dataset Loader

- File CSV dapat dibaca.
- Kolom wajib ditemukan.
- ID kosong atau duplikat terdeteksi.
- Nilai Overall/Potential tidak valid terdeteksi.
- Jumlah baris valid dan ditolak dilaporkan.

### 13.2 Unit Test Population dan Ranking

- Filter diterapkan sebelum ranking.
- Kedua ranking berisi set ID yang sama.
- Tidak ada ID duplikat.
- Ranking Overall benar secara descending.
- Ranking Potential benar secara descending.
- Tie-breaking ID ascending berjalan konsisten.
- Sampling deterministik menghasilkan anggota yang sama ketika seed dan parameter sama.

### 13.3 Unit Test LCS

Gunakan kasus:

- Sequence kosong.
- Dua sequence identik.
- Tidak ada ID yang sama.
- Sequence berbeda urutan.
- Beberapa kemungkinan LCS dengan panjang maksimum yang sama.
- Sequence satu elemen.
- Sequence ranking dengan ID unik.

Validasi hasil:

1. Panjang LCS iteratif sama dengan panjang LCS rekursif.
2. Sequence hasil adalah subsequence dari X.
3. Sequence hasil adalah subsequence dari Y.
4. Panjang sequence hasil sama dengan panjang maksimum yang dihitung.
5. Untuk input yang sama, hasil panjang kedua algoritma harus sama.

### 13.4 Integration dan Acceptance Test

Proyek dianggap memenuhi kriteria dasar jika:

- Dataset FIFA 23 dapat dimuat dan divalidasi.
- Satu populasi pemain dapat dibentuk.
- Dua ranking terbentuk dari anggota yang identik.
- Sequence menggunakan Player ID.
- Kedua algoritma mengembalikan panjang LCS yang sama.
- Website menampilkan ranking, hasil LCS, dan ringkasan similarity.
- Benchmark memakai input yang identik dan prosedurnya terdokumentasi.
- UI memberi peringatan ketika ukuran input melebihi batas aman.

---

## 14. Risiko Teknis dan Mitigasi

| Risiko | Dampak | Mitigasi |
|---|---|---|
| File CSV tidak ditemukan atau header berbeda | Dataset tidak dapat dimuat | Periksa path dan kolom wajib; tampilkan error yang jelas |
| ID pemain duplikat | Identitas sequence tidak valid | Validasi ID unik dan laporkan duplikasi |
| Overall/Potential tidak valid | Ranking salah | Validasi tipe dan rentang nilai |
| Populasi berbeda antar-ranking | Interpretasi LCS bias | Bentuk satu populasi, salin, lalu sort dua salinan |
| Tie pada rating | Ranking tidak deterministik | Gunakan ID ascending sebagai tie-breaker |
| Input terlalu besar | Memori tinggi dan proses lambat | Batasi ukuran, uji bertahap, dan catat resource |
| Kedalaman rekursi | Overhead stack atau kegagalan pada input besar | Uji batas praktis dan dokumentasikan hasil |
| Hasil LCS berbeda karena tie-breaking | Sequence hasil dapat berbeda walau panjang sama | Samakan aturan rekonstruksi atau validasi panjang dan subsequence |
| Benchmark tidak adil | Kesimpulan performa bias | Input identik, pengukuran terpisah, pengulangan, kondisi konsisten |
| Matriks DP terlalu besar untuk UI | Browser tidak responsif | Visualisasikan matriks hanya untuk input kecil |

---

## 15. Tahapan Pengembangan dan Kriteria Selesai

### Tahap 1 — Dataset Loader

- [x] Inisialisasi module Go.
- [x] Letakkan `FIFA23_official_data.csv` di `dataset/raw/`.
- [x] Buat struct `Pemain`.
- [x] Implementasikan pembacaan CSV.
- [x] Validasi kolom inti, ID unik, dan nilai rating.
- [x] Tampilkan ringkasan jumlah data valid dan tidak valid.

**Kriteria selesai:** file FIFA 23 dapat dibaca dan menghasilkan kumpulan Pemain valid.

### Tahap 2 — Population dan Ranking

- [x] Implementasikan shared population/filter.
- [x] Implementasikan sampling deterministik opsional.
- [x] Buat ranking Overall descending + ID ascending.
- [x] Buat ranking Potential descending + ID ascending.
- [x] Bentuk sequence Player ID.
- [x] Validasi kedua sequence berasal dari set ID yang sama.

**Kriteria selesai:** dua sequence ranking valid dengan populasi identik.

### Tahap 3 — Modul Algoritma LCS

- [x] Implementasikan LCS iteratif Bottom-Up.
- [x] Implementasikan LCS rekursif Top-Down dengan memoization.
- [x] Implementasikan rekonstruksi sequence LCS.
- [x] Tambahkan unit test.
- [x] Pastikan kedua algoritma menghasilkan panjang LCS sama.

**Kriteria selesai:** algoritma dapat diuji secara independen dari website.

### Tahap 4 — Benchmark

- [x] Buat generator pasangan ranking/permutasi deterministik.
- [x] Buat benchmark dua implementasi.
- [x] Ukur beberapa ukuran input secara bertahap.
- [x] Catat runtime dan memori jika memungkinkan.
- [x] Ekspor hasil benchmark untuk grafik dan laporan.

**Kriteria selesai:** tersedia hasil benchmark yang dapat direproduksi dan kondisi pengujian terdokumentasi.

### Tahap 5 — Dasar Frontend

- [x] Buat struktur HTML halaman.
- [x] Terapkan CSS design tokens dan komponen.
- [x] Implementasikan JavaScript dasar dan `fetch()`.
- [x] Buat halaman Dashboard, Analisis, dan Performa.

**Kriteria selesai:** pengguna dapat berinteraksi dengan form dan tabel statis.

### Tahap 6 — Backend HTTP

- [x] Buat server dengan `net/http`.
- [x] Sajikan template dan static files.
- [x] Implementasikan endpoint dataset summary.
- [x] Implementasikan endpoint ranking comparison.
- [x] Implementasikan endpoint benchmark.
- [x] Tambahkan validasi request dan response JSON.

**Kriteria selesai:** frontend dapat memanggil backend dan menampilkan hasil aktual.

### Tahap 7 — Visualisasi dan Integrasi Final

- [x] Tampilkan dua tabel ranking.
- [x] Tampilkan sequence LCS.
- [x] Sorot pemain yang masuk LCS.
- [x] Tampilkan similarity dengan label interpretasi yang benar.
- [x] Tampilkan tabel DP untuk input kecil.
- [x] Tampilkan tabel dan grafik benchmark.
- [x] Uji alur dari loading dataset sampai hasil ditampilkan.

**Kriteria selesai:** website menjalankan alur analisis FIFA 23 secara lengkap dan hasil dapat dijelaskan.

---

## 16. Cara Menjalankan Proyek

Module Go (`fifa23-lcs-analyzer`, Go 1.22+) sudah tersedia di `go.mod`.

```bash
# Menjalankan unit test
go test ./...

# Menjalankan benchmark Go
go test ./internal/tubes -run=^$ -bench=. -benchmem

# Menjalankan web server (buka http://localhost:8080)
go run ./cmd/server

# Membangun versi GitHub Pages ke docs/
GOOS=js GOARCH=wasm go build -o docs/static/lcs.wasm ./cmd/wasm
go run ./cmd/staticgen -out docs

# Deploy Render: memakai Dockerfile + render.yaml (populasi 3.000, benchmark 2.000)
```

Detail flag server ada di bagian 20.1.

---

## 17. Keputusan Proyek

### 17.1 Sudah Ditetapkan

- Topik: **Membandingkan urutan peringkat pemain berdasarkan Overall dan Potential menggunakan LCS**.
- Dataset: FIFA Player Stats Database – FIFA 23 saja.
- File: `FIFA23_official_data.csv`.
- Elemen sequence: Player ID.
- Metode populasi: Same Population.
- Ranking pertama: Overall descending, tie-breaker ID ascending.
- Ranking kedua: Potential descending, tie-breaker ID ascending.
- Algoritma pertama: Iteratif Bottom-Up DP.
- Algoritma kedua: Rekursif Top-Down DP dengan Memoization.
- Platform: website.
- Backend dan bahasa utama: Go.
- Frontend: HTML, CSS, JavaScript.
- Grafik: Chart.js.

### 17.2 Perlu Diuji atau Diputuskan saat Implementasi

Semua butir di bawah sudah diuji dan diputuskan; hasilnya ada di bagian 20.4.

- Batas maksimum populasi yang layak pada perangkat pengembangan.
- Apakah analisis default menggunakan seluruh pemain atau sampel deterministik.
- Kriteria filter populasi yang akan disediakan di UI.
- Ukuran maksimum untuk visualisasi tabel DP.
- Jumlah pengulangan dan konfigurasi benchmark final.
- Apakah export hasil ranking/LCS diperlukan.

---

## 18. Prinsip Pengembangan

1. Prioritaskan kebenaran data dan algoritma sebelum mempercantik tampilan.
2. Gunakan hanya dataset FIFA 23 pada proyek ini.
3. Bentuk satu populasi yang sama sebelum membuat dua ranking.
4. Gunakan Player ID sebagai elemen sequence, bukan nama pemain atau rating.
5. Terapkan tie-breaking yang deterministik pada kedua ranking.
6. Jangan menafsirkan panjang LCS sebagai korelasi statistik Overall dan Potential.
7. Kedua algoritma harus menerima pasangan sequence yang identik.
8. Pisahkan waktu algoritma dari loading CSV, sorting ranking, HTTP, dan render UI.
9. Catat batas memori dan rekursi secara jujur.
10. Gunakan angka hasil eksperimen yang benar-benar diukur; jangan memasukkan angka ilustrasi sebagai hasil.
11. Jika beberapa LCS memiliki panjang maksimum yang sama, validasi panjang dan keabsahan subsequence, bukan hanya kesamaan teks hasil.

---

## 19. Referensi

- Dataset: [Kaggle – FIFA Player Stats Database (FIFA 23 file)](https://www.kaggle.com/datasets/bryanb/fifa-player-stats-database/data?select=FIFA23_official_data.csv)
- Go documentation: <https://go.dev/doc/>
- Go `net/http`: <https://pkg.go.dev/net/http>
- Go `html/template`: <https://pkg.go.dev/html/template>
- Go `encoding/csv`: <https://pkg.go.dev/encoding/csv>
- Go `testing`: <https://pkg.go.dev/testing>
- Chart.js: <https://www.chartjs.org/docs/latest/>

Dokumen ini merupakan **blueprint teknis** untuk pengembangan FIFA 23 LCS Analyzer. Nilai jumlah pemain dan hasil validasi dataset merujuk pada file yang pernah diunggah dan diperiksa dalam percakapan. Loader tetap harus melakukan validasi ulang terhadap salinan `dataset/raw/FIFA23_official_data.csv` yang benar-benar digunakan di repository.

---

## 20. Catatan Implementasi (hasil pengerjaan)

Bagian ini mencatat keputusan yang diambil saat implementasi dan hasil uji kelayakan yang benar-benar diukur.

### 20.1 Cara menjalankan

```bash
# Go 1.22+ (memakai pola routing net/http "GET /path")
go test ./...                                         # unit test
go test ./internal/tubes -run=^$ -bench=. -benchmem     # benchmark standar Go
go run ./cmd/server                                   # buka http://localhost:8080
```

Flag server:

| Flag | Default | Keterangan |
|---|---|---|
| `-addr` | `:8080` | alamat HTTP |
| `-data` | `dataset/raw/FIFA23_official_data.csv` | path CSV |
| `-web` | `.` | folder berisi `templates/` dan `static/` |
| `-max-population` | `5000` | batas populasi Ranking/Analisis. Gunakan `17660` untuk seluruh pemain (tabel DP 4 × (N+1)² byte ≈ 1,25 GB per algoritma) |
| `-max-benchmark` | `10000` | batas n per titik benchmark lewat website |
| `-max-dp` | `15` | jumlah pemain maksimal yang digambar di tabel DP; populasi lebih besar ditampilkan sebagai cuplikan |
| `-baseline-trials` | `30` | jumlah permutasi acak pembanding (dikurangi otomatis untuk N besar, minimal 5) |

Build GitHub Pages (`cmd/staticgen`) memakai batas lebih kecil: populasi 3.000 dan benchmark 2.000, karena komputasi berjalan di browser lewat WebAssembly. Frontend membaca batas dari konfigurasi runtime (`/api/config` atau `window.LCS_STATIC`), sehingga UI dan backend selalu memakai angka yang sama.

Jika CSV tidak ditemukan atau header tidak sesuai, server tetap berjalan dan setiap halaman menampilkan pesan error.

### 20.2 Halaman dan endpoint

| Halaman | Isi |
|---|---|
| `/` | Dashboard: ringkasan dataset, cara kerja, analisis terakhir (disimpan di browser) |
| `/analisis` | Satu form populasi untuk tiga card: Ranking, Analisis LCS, Tabel DP. Satu submit mengisi ketiganya |
| `/analisis#ranking` | Dua tabel ranking (cari, filter "hanya LCS", paginasi, export CSV) |
| `/analisis#lcs` | Relasi DP + definisi X/Y/n/m, sequence X/Y, LCS iteratif & rekursif, similarity, pembanding acak, uji sensitivitas tie-breaker, checklist validasi, tabel pemain LCS, export CSV |
| `/analisis#dp` | Tabel DP iteratif dan memo rekursif (sel −1 = tidak dikunjungi) dengan jalur backtracking; populasi > `-max-dp` ditampilkan sebagai cuplikan dari populasi yang sama |
| `/performance` | Benchmark, grafik waktu / operasi dasar / waktu per state potensial / alokasi heap (Chart.js, unduh PNG), kompleksitas, kondisi eksperimen, export CSV |

Alamat lama `/ranking`, `/analysis`, dan `/dp` dialihkan ke card yang sesuai (filter di query string ikut dibawa); `/dataset` dialihkan ke Dashboard. Versi GitHub Pages membuat halaman redirect yang sama lewat `cmd/staticgen`. Rancangan awal berupa halaman terpisah (Dataset, Ranking, LCS, DP) sudah digantikan struktur ini; bagian 11.6–11.11 menjelaskan tampilan terbarunya.

Bila `sample_size` lebih besar dari jumlah pemain yang cocok, semua pemain yang cocok dipakai; `population.sample_size` tetap mencatat jumlah yang diminta dan `population.size` jumlah yang tampil.

| Endpoint | Fungsi |
|---|---|
| `GET /api/dataset/summary` | ringkasan hasil loader |
| `GET /api/dataset/filters` | posisi, klub, rentang usia yang benar-benar ada di file |
| `GET /api/config` | batas aman dan pola benchmark |
| `POST /api/ranking/compare` | populasi → dua ranking → LCS iteratif & rekursif → validasi |
| `POST /api/lcs/dp-table` | tabel DP + memo; populasi di atas `-max-dp` memakai cuplikan |
| `POST /api/benchmark` | benchmark pada pola `dataset`, `near_identical`, `random`, `block_moves` |

Request `compare`/`dp-table` memakai format bagian 10.4 (`population.mode` = `all_valid` atau `sample`, plus `sample_size`, `seed`, `filters.position`, `filters.club`, `filters.age_min`, `filters.age_max`).

### 20.3 Keputusan teknis

- **Tabel DP bertipe `int32`** dalam satu slice kontigu: memori menjadi setengah dari `int` 64-bit (±1,25 GB untuk 17.660 × 17.660).
- **Sentinel memo = −1**, sehingga nilai 0 yang sah bisa dibedakan dari state yang belum dihitung.
- **Gaya kode** mengikuti `tubes.go`: backend di package `internal/tubes` (algoritma LCS dipisah ke `lcs_iteratif.go`, `lcs_rekursif.go`, `lcs.go`), nama function/tipe/variabel berbahasa Indonesia, loop `for i := 0; i < n; i++`, tanpa `_` maupun variabel `err` (function mengembalikan pesan `string`, error library ditampung di `gagal`), dan sorting manual (insertion sort + merge sort) sebagai pengganti `sort.Slice`. Tabel `int32` kontigu, sentinel, aturan backtracking, dan format JSON API tidak berubah.
- **Tie-breaking rekonstruksi sama untuk kedua algoritma** (atas = kiri → pilih atas). Hasilnya, sequence LCS iteratif dan rekursif identik. Pengujian tetap memeriksa panjang dan validitas subsequence.
- **Sampling deterministik**: partial Fisher–Yates dengan `math/rand` ber-seed pada populasi terurut ID, tanpa melihat Overall/Potential.
- **ID duplikat**: semua baris yang ID-nya duplikat ditolak dan dilaporkan; tidak ada yang dipilih diam-diam.
- **Satu komputasi berat dalam satu waktu** (semaphore) dan `runtime.GC()` di antara iteratif dan rekursif, agar dua tabel besar tidak tersimpan bersamaan.
- **Benchmark** mengukur waktu di sekitar pemanggilan algoritma (termasuk alokasi tabel dan rekonstruksi) dengan jam monotonic beresolusi tinggi (`QueryPerformanceCounter` di Windows, `time.Now` di sistem lain). Satu sampel berlangsung minimal 1 ms: eksekusi yang lebih singkat diulang di dalam sampel lalu dirata-rata, sehingga n kecil tidak tercatat 0. Dilaporkan median dari beberapa pengulangan, serta `runtime.MemStats.TotalAlloc` untuk alokasi heap per eksekusi. Alokasi heap **bukan** puncak RAM proses dan tidak menghitung stack rekursi. Sorting ranking `O(N log N)` disiapkan sebelum timer dan tidak ikut diukur; rekonstruksi `O(n + m)` ikut diukur. Hasil diverifikasi sebelum diterima.
- **Kompleksitas.** Ukuran input n = |X|, m = |Y|; operasi dasar = membandingkan `X[i-1]` dengan `Y[j-1]` lalu mengisi satu state. Setiap state dihitung paling banyak sekali (iteratif tepat sekali, rekursif + memo paling banyak sekali), sehingga waktu `O(n × m)`. Pada Same Population n = m = N → `O(N²)` ditambah stack `O(N)` untuk rekursif. Contoh persamaan karakteristik pada materi 03b tidak dipaksakan ke LCS karena DP ini tidak dianalisis lewat relasi rekurens satu variabel.

### 20.4 Uji kelayakan ukuran populasi (hasil terukur)

**Hasil aktual** pada lingkungan pengembangan (Go 1.24, linux/amd64, Intel Xeon 2,30 GHz, 2 core, RAM 8 GB). Sampel deterministik seed 42, satu kali jalan. “Memori proses” adalah pemakaian RAM proses (perkiraan), berbeda dengan alokasi heap per eksekusi di halaman Performa. Ulangi di perangkat Anda sebelum mengutip angka ini di laporan.

| n | Panjang LCS | LCS Similarity | Iteratif | Rekursif + memo | Memori proses |
|---:|---:|---:|---:|---:|---:|
| 2.000 | 394 | 19,70% | 9 ms | 23 ms | ±40 MB |
| 5.000 | 973 | 19,46% | 56 ms | 152 ms | ±123 MB |
| 10.000 | 1.892 | 18,92% | 247 ms | 582 ms | ±411 MB |
| 17.660 (semua) | 3.332 | 18,87% | 725 ms | 1,92 s | ±1,2 GB |

Kesimpulan untuk bagian 17.2:

- Seluruh 17.660 pemain **dapat** diproses di perangkat ini, termasuk kedalaman rekursi ±35.000 (stack goroutine Go tumbuh dinamis). Batas default tetap 5.000 agar aman di laptop dengan RAM lebih kecil; aktifkan dengan `-max-population 17660`.
- Default analisis: sampel deterministik N = 500, seed 42.
- Filter UI: posisi (posisi skuad pada file), klub, dan rentang usia.
- Visualisasi DP: maksimum 15 pemain.
- Benchmark website: server lokal ukuran 1–10.000 dengan 10 pengulangan (maks. n = 10.000, 20 pengulangan); GitHub Pages dan Render maks. n = 2.000. Ukuran lebih besar dijalankan lewat `go test -bench`.
- Export CSV tersedia untuk ranking, hasil LCS, dan benchmark.

### 20.5 Pembanding urutan acak, sensitivitas tie-breaker, dan waktu per state

Dua tambahan untuk mendukung tujuan analisis kompleksitas dan penafsiran hasil:

**Pembanding urutan acak** (card Analisis LCS di halaman Analisis). Persentase LCS saja belum menjawab "seberapa mirip". Karena itu aplikasi mengacak sequence Overall sebanyak 30 kali (flag `-baseline-trials`; Fisher–Yates ber-seed, seed sama dengan seed populasi) dan menghitung panjang LCS terhadap setiap acakan. Setiap trial berbiaya O(N²), jadi untuk N besar jumlah trial dikurangi otomatis agar total state ≤ 10⁹ (minimal 5 trial); jumlah yang diminta dan yang dijalankan sama-sama dilaporkan, bersama seed, rata-rata, minimum, maksimum, dan rata-rata similarity. Panjang LCS ini dihitung dengan DP dua baris (`panjangLCS` di `lcs.go`, ruang O(m)) hanya sebagai patokan; dua implementasi utama yang dibandingkan tetap iteratif dan rekursif. Rasio = panjang LCS Overall vs Potential ÷ rata-rata panjang LCS acak. Sebagai *perkiraan teoretis* (bukan hasil ukur), LCS dua permutasi acak berukuran N mendekati 2√N. Rasio hanya dibandingkan antar-populasi berukuran sama, karena nilainya ikut bertambah saat N membesar.

Hasil aktual (server lokal, Go 1.27.5, windows/amd64, sampel seed 42, 30 trial):

| N | LCS Overall vs Potential | Rata-rata LCS acak | Min–maks acak | 2√N (teoretis) | Rasio |
|---:|---:|---:|---:|---:|---:|
| 500 | 116 (23,20%) | 39,97 (7,99%) | 36–44 | 44,7 | 2,90× |
| 5.000 | 973 (19,46%) | 134,90 (2,70%) | 130–145 | 141,4 | 7,21× |

**Uji sensitivitas tie-breaker** (card Analisis LCS). Overall/Potential bernilai bulat sehingga hampir semua pemain berada di kelompok seri (sampel 500: 499 pemain pada Overall, 494 pada Potential). Populasi yang sama diurutkan ulang dengan tie-breaker Player ID **menurun**, lalu hanya panjang LCS-nya dihitung (`panjangLCS`, memori O(N)). Hasil ini dilaporkan terpisah dan tidak mengubah hasil utama (Player ID menaik). Hasil aktual seed 42: N = 500 → 115 (selisih −1); N = 5.000 → 974 (selisih +1). Artinya pengaruh tie-breaker terhadap panjang LCS kecil pada sampel ini, tetapi tetap merupakan keterbatasan yang perlu disebut di laporan.

**Waktu (ternormalisasi) per state potensial** (halaman Performa). Kolom "Iteratif / state" dan "Rekursif / state" = waktu median ÷ (n × m). Penyebut n × m adalah jumlah state *potensial*: iteratif mengisi semuanya, sedangkan rekursif + memo bisa hanya menghitung sebagian (kolom "State memo dihitung"). Jika kompleksitas waktu O(n × m), nilai ini relatif stabil saat n bertambah; garis yang datar adalah indikasi empiris, bukan bukti matematis. Contoh hasil pengukuran lama (permutasi acak, seed 42, 10 pengulangan): dari n = 100 ke 2.000 jumlah state naik 400×, sedangkan waktu per state tetap ±1,8–2,5 ns (iteratif) dan ±5,3–6,4 ns (rekursif). Ulangi di perangkat Anda sebelum mengutip angka ini.

**Rasio rek/it** = waktu median rekursif ÷ waktu median iteratif pada n yang sama; tidak dihitung bila salah satu waktu di bawah resolusi timer. Titik yang di bawah resolusi timer tidak digambar sebagai 0.

### 20.6 Cara jalan dan file pendukung

Struktur folder lengkap ada di bagian 6. Catatan tambahan:

- **Server lokal** (`cmd/server`): backend Go melayani halaman dan API.
- **Render** (`Dockerfile`, `render.yaml`): image Docker menjalankan `cmd/server` dengan `-max-population 3000 -max-benchmark 2000` agar aman di instance gratis (RAM 512 MB).
- **GitHub Pages** (`cmd/wasm`, `cmd/staticgen`): backend yang sama dikompilasi ke WebAssembly dan dijalankan di Web Worker (`static/js/wasm-worker.js`), sehingga halaman tidak membeku saat menghitung. `cmd/staticgen` merender halaman ke `docs/`, menyalin `static/`, dataset, dan `wasm_exec.js`, serta menulis halaman redirect alamat lama. Batasnya populasi 3.000 dan benchmark 2.000.
- Chart.js 4.6.3 (MIT) disertakan di `static/vendor/` sehingga website berjalan tanpa internet.
