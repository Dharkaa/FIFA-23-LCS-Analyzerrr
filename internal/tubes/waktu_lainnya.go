//go:build !windows

package tubes

import "time"

// ==================== PENGUKUR WAKTU (LINUX, MAC, BROWSER) ====================

var titikNolPewaktu = time.Now()

// namaPewaktu mengembalikan nama pengukur waktu yang dipakai.
func namaPewaktu() string {
	return "time.Now (monotonic)"
}

// waktuSekarangNs mengembalikan waktu saat ini dalam nanodetik.
func waktuSekarangNs() int64 {
	return time.Since(titikNolPewaktu).Nanoseconds()
}
