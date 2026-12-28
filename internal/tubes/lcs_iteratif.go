package tubes

// ==================== LCS ITERATIF (BOTTOM-UP DYNAMIC PROGRAMMING) ====================

// lcsIteratifTabel mengisi tabel DP LCS secara iteratif (bottom-up).
func lcsIteratifTabel(x, y []int) TabelDP {
	n := len(x)
	m := len(y)
	tabel := buatTabel(n, m)
	lebar := tabel.JumlahKolom

	for i := 1; i <= n; i++ {
		barisIni := tabel.Isi[i*lebar : (i+1)*lebar]
		barisAtas := tabel.Isi[(i-1)*lebar : i*lebar]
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
	}
	return tabel
}

// lcsIteratif menghitung LCS secara iteratif dan mengembalikan panjang serta urutannya.
func lcsIteratif(x, y []int) HasilLCS {
	tabel := lcsIteratifTabel(x, y)
	urutan := ambilUrutanSaja(rekonstruksiLCS(tabel, x, y))
	return HasilLCS{Panjang: int(nilaiSel(tabel, len(x), len(y))), Urutan: urutan}
}
