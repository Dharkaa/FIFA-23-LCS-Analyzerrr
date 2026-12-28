//go:build js && wasm

// Command wasm menjalankan API FIFA 23 LCS Analyzer di browser lewat WebAssembly.
package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall/js"

	"fifa23-lcs-analyzer/internal/tubes"
)

var rute http.Handler

// main mendaftarkan function goInit dan goApi agar bisa dipanggil dari JavaScript.
func main() {
	js.Global().Set("goInit", js.FuncOf(siapkan))
	js.Global().Set("goApi", js.FuncOf(panggilAPI))
	select {}
}

// siapkan memuat dataset dari JavaScript dan menyiapkan server.
func siapkan(this js.Value, args []js.Value) any {
	isiCSV := make([]byte, args[0].Get("length").Int())
	js.CopyBytesToGo(isiCSV, args[0])

	var batas tubes.Batas
	gagal := json.Unmarshal([]byte(args[1].String()), &batas)
	if gagal != nil {
		return "limits tidak valid: " + gagal.Error()
	}
	dataset, pesanGagalMuat := tubes.MuatDatasetDariTeks(bytes.NewReader(isiCSV))
	pesanGagal := tubes.SiapkanServer(dataset, pesanGagalMuat, batas, "")
	if pesanGagal != "" {
		return pesanGagal
	}
	rute = tubes.DaftarRute()
	if pesanGagalMuat != "" {
		return "dataset gagal dimuat: " + pesanGagalMuat
	}
	return ""
}

// panggilAPI menjalankan satu request API dan mengembalikan hasilnya ke JavaScript.
func panggilAPI(this js.Value, args []js.Value) any {
	metode := args[0].String()
	alamat := args[1].String()
	body := args[2].String()
	permintaan := httptest.NewRequest(metode, alamat, strings.NewReader(body))
	if body != "" {
		permintaan.Header.Set("Content-Type", "application/json")
	}
	rekaman := httptest.NewRecorder()
	rute.ServeHTTP(rekaman, permintaan)
	return map[string]any{"status": rekaman.Code, "body": rekaman.Body.String()}
}
