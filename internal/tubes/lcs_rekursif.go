package tubes

// ==================== LCS REKURSIF (TOP-DOWN DYNAMIC PROGRAMMING + MEMOISASI) ====================

// belumDihitung menandai state memo yang belum dihitung.
const belumDihitung int32 = -1

// lcsRekursifMemo mengisi tabel memo LCS secara rekursif (top-down dengan memoisasi).
func lcsRekursifMemo(x, y []int) TabelDP {
	n := len(x)
	m := len(y)
	memo := buatTabel(n, m)
	lebar := memo.JumlahKolom

	for i := 1; i <= n; i++ {
		baris := memo.Isi[i*lebar : (i+1)*lebar]
		for j := 1; j <= m; j++ {
			baris[j] = belumDihitung
		}
	}

	data := &dataRekursif{x: x, y: y, memo: memo.Isi, lebar: lebar}
	solve(data, n, m)
	return memo
}

// dataRekursif menyimpan input dan memo yang dipakai bersama oleh semua pemanggilan solve.
type dataRekursif struct {
	x, y  []int
	memo  []int32
	lebar int
}

// solve menghitung panjang LCS dari X[0..i-1] dan Y[0..j-1] secara rekursif.
func solve(data *dataRekursif, i, j int) int32 {
	if i == 0 || j == 0 {
		return 0
	}
	posisi := i*data.lebar + j
	if data.memo[posisi] != belumDihitung {
		return data.memo[posisi]
	}

	var hasil int32
	if data.x[i-1] == data.y[j-1] {
		hasil = 1 + solve(data, i-1, j-1)
	} else {
		atas := solve(data, i-1, j)
		kiri := solve(data, i, j-1)
		if atas >= kiri {
			hasil = atas
		} else {
			hasil = kiri
		}
	}
	data.memo[posisi] = hasil
	return hasil
}

// lcsRekursif menghitung LCS secara rekursif dan mengembalikan panjang serta urutannya.
func lcsRekursif(x, y []int) HasilLCS {
	memo := lcsRekursifMemo(x, y)
	urutan := ambilUrutanSaja(rekonstruksiLCS(memo, x, y))
	return HasilLCS{Panjang: int(nilaiSel(memo, len(x), len(y))), Urutan: urutan}
}

// hitungSelTerhitung menghitung jumlah state memo yang benar-benar dihitung oleh rekursi.
func hitungSelTerhitung(memo TabelDP) int {
	jumlah := 0
	for i := 1; i < memo.JumlahBaris; i++ {
		for j := 1; j < memo.JumlahKolom; j++ {
			if nilaiSel(memo, i, j) != belumDihitung {
				jumlah++
			}
		}
	}
	return jumlah
}
