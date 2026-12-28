// Command staticgen membangun versi statis website untuk GitHub Pages.
//
//	GOOS=js GOARCH=wasm go build -o docs/static/lcs.wasm ./cmd/wasm
//	go run ./cmd/staticgen
package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"fifa23-lcs-analyzer/internal/tubes"
)

var daftarHalaman = []string{"", "analisis", "performance"}

// main merender semua halaman dan menyalin file pendukung ke folder output.
func main() {
	folderKeluaran := flag.String("out", "docs", "folder output")
	lokasiData := flag.String("data", "dataset/raw/FIFA23_official_data.csv", "path CSV FIFA 23")
	flag.Parse()

	batas := tubes.Batas{
		MaksPopulasi:        3000,
		MaksUkuranBenchmark: 2000,
		MaksJumlahUkuran:    12,
		MaksPengulangan:     20,
		MaksDP:              15,
		TrialPembanding:     tubes.TrialPembandingDefault,
	}

	dataset, pesanGagal := tubes.MuatDatasetDariFile(*lokasiData)
	hentikanJikaAdaPesan(pesanGagal)
	hentikanJikaAdaPesan(tubes.SiapkanServer(dataset, "", batas, "."))
	rute := tubes.DaftarRute()
	teksBatas, gagal := json.Marshal(batas)
	hentikanJikaGagal(gagal)

	for i := 0; i < len(daftarHalaman); i++ {
		halaman := daftarHalaman[i]
		rekaman := httptest.NewRecorder()
		rute.ServeHTTP(rekaman, httptest.NewRequest("GET", "/"+halaman, nil))
		if rekaman.Code != 200 {
			log.Fatalf("halaman /%s: HTTP %d", halaman, rekaman.Code)
		}
		awalan := "./"
		if halaman != "" {
			awalan = "../"
		}
		html := ubahKeLinkRelatif(rekaman.Body.String(), awalan)
		skripAwal := `<script>window.LCS_STATIC={base:"` + awalan + `",limits:` + string(teksBatas) + `};</script>` + "\n  "
		html = strings.Replace(html, `<script src="`+awalan+`static/js/app.js`, skripAwal+`<script src="`+awalan+`static/js/app.js`, 1)
		folder := filepath.Join(*folderKeluaran, halaman)
		hentikanJikaGagal(os.MkdirAll(folder, 0o755))
		hentikanJikaGagal(os.WriteFile(filepath.Join(folder, "index.html"), []byte(html), 0o644))
	}

	for i := 0; i < len(tubes.DaftarAlihan); i++ {
		tulisHalamanAlihan(*folderKeluaran, tubes.DaftarAlihan[i])
	}

	salinFolder("static", filepath.Join(*folderKeluaran, "static"))
	salinFile(*lokasiData, filepath.Join(*folderKeluaran, "static", "data", "FIFA23_official_data.csv"))
	lokasiWasmExec := filepath.Join(runtime.GOROOT(), "lib", "wasm", "wasm_exec.js")
	if !adaFile(lokasiWasmExec) {
		lokasiWasmExec = filepath.Join(runtime.GOROOT(), "misc", "wasm", "wasm_exec.js")
	}
	salinFile(lokasiWasmExec, filepath.Join(*folderKeluaran, "static", "js", "wasm_exec.js"))
	hentikanJikaGagal(os.WriteFile(filepath.Join(*folderKeluaran, ".nojekyll"), nil, 0o644))
	log.Printf("situs statis ditulis ke %s/", *folderKeluaran)
}

// ubahKeLinkRelatif mengubah link absolut di HTML menjadi link relatif.
func ubahKeLinkRelatif(html, awalan string) string {
	daftarAtribut := []string{`href="/`, `src="/`}
	for i := 0; i < len(daftarAtribut); i++ {
		atribut := daftarAtribut[i]
		tanpaGaris := atribut[:len(atribut)-1]
		html = strings.ReplaceAll(html, atribut+`static/`, tanpaGaris+awalan+`static/`)
		for j := 1; j < len(daftarHalaman); j++ {
			halaman := daftarHalaman[j]
			html = strings.ReplaceAll(html, atribut+halaman+`"`, tanpaGaris+awalan+halaman+`/"`)
			html = strings.ReplaceAll(html, atribut+halaman+`#`, tanpaGaris+awalan+halaman+`/#`)
		}
		html = strings.ReplaceAll(html, atribut+`"`, tanpaGaris+awalan+`"`)
	}
	return html
}

// tulisHalamanAlihan membuat halaman redirect untuk alamat lama.
func tulisHalamanAlihan(folderKeluaran string, alihan tubes.Alihan) {
	tujuan := "../"
	skrip := `location.replace("../");`
	if alihan.Bagian != "" {
		tujuan = "../" + alihan.Ke + "/"
		skrip = `location.replace("` + tujuan + `" + location.search + "#` + alihan.Bagian + `");`
		tujuan += "#" + alihan.Bagian
	}
	html := `<!DOCTYPE html>
<html lang="id"><head><meta charset="utf-8"><title>Halaman dipindahkan</title>
<script>` + skrip + `</script></head>
<body><p>Halaman ini sudah pindah. <a href="` + tujuan + `">Buka halaman baru</a></p></body></html>
`
	folder := filepath.Join(folderKeluaran, alihan.Dari)
	hentikanJikaGagal(os.MkdirAll(folder, 0o755))
	hentikanJikaGagal(os.WriteFile(filepath.Join(folder, "index.html"), []byte(html), 0o644))
}

// salinFolder menyalin seluruh isi folder ke folder tujuan.
func salinFolder(asal, tujuan string) {
	daftarIsi, gagal := os.ReadDir(asal)
	hentikanJikaGagal(gagal)
	hentikanJikaGagal(os.MkdirAll(tujuan, 0o755))
	for i := 0; i < len(daftarIsi); i++ {
		nama := daftarIsi[i].Name()
		if daftarIsi[i].IsDir() {
			salinFolder(filepath.Join(asal, nama), filepath.Join(tujuan, nama))
		} else {
			salinFile(filepath.Join(asal, nama), filepath.Join(tujuan, nama))
		}
	}
}

// salinFile menyalin satu file ke lokasi tujuan.
func salinFile(asal, tujuan string) {
	isi, gagal := os.ReadFile(asal)
	hentikanJikaGagal(gagal)
	hentikanJikaGagal(os.MkdirAll(filepath.Dir(tujuan), 0o755))
	hentikanJikaGagal(os.WriteFile(tujuan, isi, 0o644))
}

// adaFile memeriksa apakah sebuah file ada.
func adaFile(lokasi string) bool {
	file, gagal := os.Open(lokasi)
	if gagal != nil {
		return false
	}
	file.Close()
	return true
}

// hentikanJikaGagal menghentikan program bila operasi file gagal.
func hentikanJikaGagal(gagal error) {
	if gagal != nil {
		log.Fatal(gagal)
	}
}

// hentikanJikaAdaPesan menghentikan program bila ada pesan kegagalan.
func hentikanJikaAdaPesan(pesan string) {
	if pesan != "" {
		log.Fatal(pesan)
	}
}
