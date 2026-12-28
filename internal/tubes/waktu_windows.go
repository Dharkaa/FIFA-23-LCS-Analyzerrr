//go:build windows

package tubes

import (
	"syscall"
	"time"
	"unsafe"
)

// ==================== PENGUKUR WAKTU KHUSUS WINDOWS ====================

var (
	kernel32        = syscall.NewLazyDLL("kernel32.dll")
	prosedurQPC     = kernel32.NewProc("QueryPerformanceCounter")
	prosedurQPF     = kernel32.NewProc("QueryPerformanceFrequency")
	frekuensiQPC    int64
	titikNolPewaktu = time.Now()
)

// init membaca frekuensi QueryPerformanceCounter saat program dimulai.
func init() {
	if prosedurQPF.Find() != nil || prosedurQPC.Find() != nil {
		return
	}
	var frekuensi int64
	prosedurQPF.Call(uintptr(unsafe.Pointer(&frekuensi)))
	if frekuensi > 0 {
		frekuensiQPC = frekuensi
	}
}

// namaPewaktu mengembalikan nama pengukur waktu yang dipakai.
func namaPewaktu() string {
	if frekuensiQPC > 0 {
		return "QueryPerformanceCounter (Windows)"
	}
	return "time.Now (monotonic)"
}

// waktuSekarangNs mengembalikan waktu saat ini dalam nanodetik.
func waktuSekarangNs() int64 {
	if frekuensiQPC == 0 {
		return time.Since(titikNolPewaktu).Nanoseconds()
	}
	var tick int64
	prosedurQPC.Call(uintptr(unsafe.Pointer(&tick)))
	return tick/frekuensiQPC*1e9 + tick%frekuensiQPC*1e9/frekuensiQPC
}
