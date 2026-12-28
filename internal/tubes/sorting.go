package tubes

// ==================== SORTING MANUAL ====================

// insertionSortInt mengurutkan daftar int dari kecil ke besar (insertion sort).
func insertionSortInt(arr []int) {
	for i := 1; i < len(arr); i++ {
		kunci := arr[i]
		j := i - 1
		for j >= 0 && arr[j] > kunci {
			arr[j+1] = arr[j]
			j--
		}
		arr[j+1] = kunci
	}
}

// insertionSortInt64 mengurutkan daftar int64 dari kecil ke besar (insertion sort).
func insertionSortInt64(arr []int64) {
	for i := 1; i < len(arr); i++ {
		kunci := arr[i]
		j := i - 1
		for j >= 0 && arr[j] > kunci {
			arr[j+1] = arr[j]
			j--
		}
		arr[j+1] = kunci
	}
}

// mergeSortIndeks mengembalikan urutan indeks hasil merge sort berdasarkan fungsi lebihDulu.
func mergeSortIndeks(jumlah int, lebihDulu func(a, b int) bool) []int {
	urutan := make([]int, jumlah)
	for i := 0; i < jumlah; i++ {
		urutan[i] = i
	}
	sementara := make([]int, jumlah)
	mergeSortBagian(urutan, sementara, 0, jumlah, lebihDulu)
	return urutan
}

// mergeSortBagian mengurutkan urutan[kiri:kanan] secara rekursif (bagian dari merge sort).
func mergeSortBagian(urutan, sementara []int, kiri, kanan int, lebihDulu func(a, b int) bool) {
	if kanan-kiri < 2 {
		return
	}
	tengah := (kiri + kanan) / 2
	mergeSortBagian(urutan, sementara, kiri, tengah, lebihDulu)
	mergeSortBagian(urutan, sementara, tengah, kanan, lebihDulu)

	i := kiri
	j := tengah
	k := kiri
	for i < tengah && j < kanan {
		if lebihDulu(urutan[j], urutan[i]) {
			sementara[k] = urutan[j]
			j++
		} else {
			sementara[k] = urutan[i]
			i++
		}
		k++
	}
	for i < tengah {
		sementara[k] = urutan[i]
		i++
		k++
	}
	for j < kanan {
		sementara[k] = urutan[j]
		j++
		k++
	}
	for k = kiri; k < kanan; k++ {
		urutan[k] = sementara[k]
	}
}

// urutkanAngka mengurutkan daftar angka dari kecil ke besar.
func urutkanAngka(daftar []int) []int {
	urutan := mergeSortIndeks(len(daftar), func(a, b int) bool {
		return daftar[a] < daftar[b]
	})
	hasil := make([]int, len(daftar))
	for i := 0; i < len(urutan); i++ {
		hasil[i] = daftar[urutan[i]]
	}
	return hasil
}

// urutkanPemainBerdasarkanID mengurutkan salinan daftar pemain berdasarkan ID ascending.
func urutkanPemainBerdasarkanID(daftar []Pemain) []Pemain {
	urutan := mergeSortIndeks(len(daftar), func(a, b int) bool {
		return daftar[a].ID < daftar[b].ID
	})
	hasil := make([]Pemain, len(daftar))
	for i := 0; i < len(urutan); i++ {
		hasil[i] = daftar[urutan[i]]
	}
	return hasil
}

// urutkanMasalahBerdasarkanBaris mengurutkan daftar baris bermasalah berdasarkan nomor baris.
func urutkanMasalahBerdasarkanBaris(daftar []MasalahBaris) []MasalahBaris {
	urutan := mergeSortIndeks(len(daftar), func(a, b int) bool {
		return daftar[a].Baris < daftar[b].Baris
	})
	hasil := make([]MasalahBaris, len(daftar))
	for i := 0; i < len(urutan); i++ {
		hasil[i] = daftar[urutan[i]]
	}
	return hasil
}

// urutkanPilihanFilter mengurutkan pilihan dropdown filter berdasarkan abjad.
func urutkanPilihanFilter(daftar []PilihanFilter) []PilihanFilter {
	urutan := mergeSortIndeks(len(daftar), func(a, b int) bool {
		return daftar[a].Nilai < daftar[b].Nilai
	})
	hasil := make([]PilihanFilter, len(daftar))
	for i := 0; i < len(urutan); i++ {
		hasil[i] = daftar[urutan[i]]
	}
	return hasil
}
