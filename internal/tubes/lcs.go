package tubes

import "fmt"

// ==================== TIPE DATA: LCS ====================

// TabelDP adalah tabel DP (n+1) × (m+1) yang disimpan dalam satu slice.
type TabelDP struct {
	JumlahBaris int // n + 1
	JumlahKolom int // m + 1
	Isi         []int32
}

// HasilLCS adalah hasil satu algoritma LCS.
type HasilLCS struct {
	Panjang int
	Urutan  []int // salah satu LCS (berisi Player ID)
}

// Sel adalah koordinat (i, j) pada tabel DP.
type Sel struct {
	I int `json:"i"`
	J int `json:"j"`
}

// ==================== TABEL DP ====================

// buatTabel membuat tabel DP kosong berukuran (n+1) × (m+1).
func buatTabel(n, m int) TabelDP {
	return TabelDP{JumlahBaris: n + 1, JumlahKolom: m + 1, Isi: make([]int32, (n+1)*(m+1))}
}

// nilaiSel mengambil nilai DP[i][j].
func nilaiSel(tabel TabelDP, i, j int) int32 {
	return tabel.Isi[i*tabel.JumlahKolom+j]
}

// ==================== REKONSTRUKSI LCS (BACKTRACKING) ====================

// rekonstruksiLCS menyusun kembali salah satu LCS dari tabel DP beserta jalur sel yang dilalui.
func rekonstruksiLCS(tabel TabelDP, x, y []int) ([]int, []Sel) {
	i := len(x)
	j := len(y)
	terbalik := make([]int, 0, nilaiSel(tabel, i, j))
	jalur := []Sel{{I: i, J: j}}

	for i > 0 && j > 0 {
		if x[i-1] == y[j-1] {
			terbalik = append(terbalik, x[i-1])
			i--
			j--
		} else if nilaiSel(tabel, i-1, j) >= nilaiSel(tabel, i, j-1) {
			i--
		} else {
			j--
		}
		jalur = append(jalur, Sel{I: i, J: j})
	}

	for kiri, kanan := 0, len(terbalik)-1; kiri < kanan; kiri, kanan = kiri+1, kanan-1 {
		terbalik[kiri], terbalik[kanan] = terbalik[kanan], terbalik[kiri]
	}
	return terbalik, jalur
}

// ambilUrutanSaja mengambil urutan LCS dari hasil rekonstruksiLCS tanpa jalurnya.
func ambilUrutanSaja(urutan []int, jalur []Sel) []int {
	return urutan
}

// ==================== VALIDASI HASIL LCS ====================

// adalahSubsequence memeriksa apakah sub adalah subsequence dari seq.
func adalahSubsequence(sub, seq []int) bool {
	ketemu := 0
	for indeks := 0; indeks < len(seq); indeks++ {
		if ketemu < len(sub) && sub[ketemu] == seq[indeks] {
			ketemu++
		}
	}
	return ketemu == len(sub)
}

// validasiLCS memeriksa apakah hasil LCS sah untuk x dan y ("" bila sah).
func validasiLCS(hasil HasilLCS, x, y []int) string {
	if len(hasil.Urutan) != hasil.Panjang {
		return fmt.Sprintf("panjang sequence hasil (%d) ≠ panjang LCS (%d)", len(hasil.Urutan), hasil.Panjang)
	}
	if !adalahSubsequence(hasil.Urutan, x) {
		return "hasil bukan subsequence dari X"
	}
	if !adalahSubsequence(hasil.Urutan, y) {
		return "hasil bukan subsequence dari Y"
	}
	return ""
}

// ==================== PANJANG LCS HEMAT MEMORI ====================

// panjangLCS menghitung panjang LCS saja dengan memori hemat (dua baris).
func panjangLCS(x, y []int) int {
	m := len(y)
	barisAtas := make([]int32, m+1)
	barisIni := make([]int32, m+1)

	for i := 1; i <= len(x); i++ {
		idX := x[i-1]
		for j := 1; j <= m; j++ {
			if idX == y[j-1] {
				barisIni[j] = barisAtas[j-1] + 1
			} else if barisAtas[j] >= barisIni[j-1] {
				barisIni[j] = barisAtas[j]
			} else {
				barisIni[j] = barisIni[j-1]
			}
		}
		barisAtas, barisIni = barisIni, barisAtas
	}
	return int(barisAtas[m])
}
