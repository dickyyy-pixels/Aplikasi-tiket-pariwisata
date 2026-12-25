package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Struct untuk menyimpan data Destinasi Wisata
type Destinasi struct {
	ID              int
	Nama            string
	BiayaPerjalanan float64 // Biaya dasar tiket masuk/tur per orang
	BiayaAkomodasi  float64 // Biaya penginapan per orang per malam
	BiayaTransport  float64 // Biaya transportasi per orang
}

// Struct untuk Fasilitas Tambahan (Add-ons)
type Fasilitas struct {
	ID    int
	Nama  string
	Harga float64 // Harga per orang
}

// Struct untuk menyimpan data Pemesanan dan hasil kalkulasi
type Pemesanan struct {
	NamaPemesan      string
	DestinasiDipilih Destinasi
	JumlahPeserta    int
	DurasiHari       int
	FasilitasDipilih []Fasilitas
	PersenMargin     float64
	TotalPerjalanan  float64
	TotalAkomodasi   float64
	TotalTransport   float64
	TotalFasilitas   float64
	Subtotal         float64
	NominalDiskon    float64
	PersenDiskon     float64
	KeuntunganAgent  float64
	TotalHargaAkhir  float64
}

// Method untuk menghitung seluruh rincian biaya
func (p *Pemesanan) HitungBiaya() {
	peserta := float64(p.JumlahPeserta)
	hari := float64(p.DurasiHari)

	// 1. Biaya Dasar
	p.TotalPerjalanan = p.DestinasiDipilih.BiayaPerjalanan * peserta
	p.TotalAkomodasi = p.DestinasiDipilih.BiayaAkomodasi * peserta * hari
	p.TotalTransport = p.DestinasiDipilih.BiayaTransport * peserta

	// 2. Biaya Fasilitas Tambahan
	p.TotalFasilitas = 0
	for _, f := range p.FasilitasDipilih {
		p.TotalFasilitas += f.Harga * peserta
	}

	// 3. Subtotal (Modal Operasional)
	p.Subtotal = p.TotalPerjalanan + p.TotalAkomodasi + p.TotalTransport + p.TotalFasilitas

	// 4. Diskon Rombongan (Aturan: >= 10 orang diskon 10%, >= 5 orang diskon 5%)
	if p.JumlahPeserta >= 10 {
		p.PersenDiskon = 10.0
	} else if p.JumlahPeserta >= 5 {
		p.PersenDiskon = 5.0
	} else {
		p.PersenDiskon = 0.0
	}
	p.NominalDiskon = p.Subtotal * (p.PersenDiskon / 100.0)

	biayaSetelahDiskon := p.Subtotal - p.NominalDiskon

	// 5. Keuntungan Penyelenggara (Margin dihitung dari biaya operasional setelah diskon)
	p.KeuntunganAgent = biayaSetelahDiskon * (p.PersenMargin / 100.0)

	// 6. Total Harga yang harus dibayar pelanggan
	p.TotalHargaAkhir = biayaSetelahDiskon + p.KeuntunganAgent
}

// Method untuk mencetak invoice/struk pemesanan
func (p *Pemesanan) CetakRincian() {
	fmt.Println("\n=======================================================")
	fmt.Println("              RINCIAN PEMESANAN PAKET WISATA           ")
	fmt.Println("=======================================================")
	fmt.Printf("Nama Pemesan      : %s\n", p.NamaPemesan)
	fmt.Printf("Destinasi         : %s (%d Hari)\n", p.DestinasiDipilih.Nama, p.DurasiHari)
	fmt.Printf("Jumlah Peserta    : %d Orang\n", p.JumlahPeserta)
	fmt.Println("-------------------------------------------------------")
	fmt.Printf("1. Biaya Perjalanan       : Rp %12.2f\n", p.TotalPerjalanan)
	fmt.Printf("2. Biaya Akomodasi        : Rp %12.2f\n", p.TotalAkomodasi)
	fmt.Printf("3. Biaya Transportasi     : Rp %12.2f\n", p.TotalTransport)
	fmt.Printf("4. Fasilitas Tambahan     : Rp %12.2f\n", p.TotalFasilitas)
	if len(p.FasilitasDipilih) > 0 {
		for _, f := range p.FasilitasDipilih {
			fmt.Printf("   - %s (Rp %.0f/org)\n", f.Nama, f.Harga)
		}
	} else {
		fmt.Println("   - Tidak ada fasilitas tambahan")
	}
	fmt.Println("-------------------------------------------------------")
	fmt.Printf("Subtotal Biaya Operasional: Rp %12.2f\n", p.Subtotal)
	fmt.Printf("Diskon Rombongan (%.0f%%)   : -Rp %11.2f\n", p.PersenDiskon, p.NominalDiskon)
	fmt.Printf("Keuntungan Agent (%.0f%%)   : +Rp %11.2f\n", p.PersenMargin, p.KeuntunganAgent)
	fmt.Println("=======================================================")
	fmt.Printf("TOTAL HARGA PAKET         : Rp %12.2f\n", p.TotalHargaAkhir)
	fmt.Printf("Harga per Peserta         : Rp %12.2f\n", p.TotalHargaAkhir/float64(p.JumlahPeserta))
	fmt.Println("=======================================================")
}

// Fungsi bantuan untuk membaca input dari terminal
func bacaInput(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	// Data Master Destinasi
	daftarDestinasi := []Destinasi{
		{ID: 1, Nama: "Bali (Kuta - Ubud)", BiayaPerjalanan: 500000, BiayaAkomodasi: 450000, BiayaTransport: 600000},
		{ID: 2, Nama: "Yogyakarta (Borobudur - Malioboro)", BiayaPerjalanan: 300000, BiayaAkomodasi: 300000, BiayaTransport: 400000},
		{ID: 3, Nama: "Labuan Bajo (Pulau Komodo)", BiayaPerjalanan: 1200000, BiayaAkomodasi: 800000, BiayaTransport: 1500000},
		{ID: 4, Nama: "Bromo - Malang", BiayaPerjalanan: 350000, BiayaAkomodasi: 350000, BiayaTransport: 450000},
	}

	// Data Master Fasilitas Tambahan
	daftarFasilitas := []Fasilitas{
		{ID: 1, Nama: "Dokumentasi Drone & Fotografer", Harga: 150000},
		{ID: 2, Nama: "Asuransi Perjalanan Premium", Harga: 75000},
		{ID: 3, Nama: "Paket Makan Fullboard (3x sehari)", Harga: 250000},
		{ID: 4, Nama: "Tour Guide Khusus Bahasa Asing", Harga: 200000},
	}

	fmt.Println("=== SISTEM PENGELOLAAN PEMESANAN PAKET WISATA ===")

	// Input Nama Pemesan
	nama := bacaInput(reader, "Masukkan Nama Pemesan: ")

	// Pilih Destinasi
	fmt.Println("\n--- Daftar Destinasi Wisata ---")
	for _, d := range daftarDestinasi {
		fmt.Printf("%d. %s (Tiket: Rp%.0f | Hotel/mlm: Rp%.0f | Transport: Rp%.0f)\n",
			d.ID, d.Nama, d.BiayaPerjalanan, d.BiayaAkomodasi, d.BiayaTransport)
	}
	idDestinasi, _ := strconv.Atoi(bacaInput(reader, "Pilih Nomor Destinasi: "))

	var destinasiTerpilih Destinasi
	found := false
	for _, d := range daftarDestinasi {
		if d.ID == idDestinasi {
			destinasiTerpilih = d
			found = true
			break
		}
	}
	if !found {
		fmt.Println("Destinasi tidak valid! Program dihentikan.")
		return
	}

	// Input Jumlah Peserta dan Durasi
	peserta, _ := strconv.Atoi(bacaInput(reader, "Masukkan Jumlah Peserta (orang): "))
	if peserta <= 0 {
		peserta = 1
	}

	durasi, _ := strconv.Atoi(bacaInput(reader, "Masukkan Durasi Menginap (malam/hari): "))
	if durasi <= 0 {
		durasi = 1
	}

	// Pilih Fasilitas Tambahan (Bisa lebih dari satu)
	fmt.Println("\n--- Daftar Fasilitas Tambahan (Opsional) ---")
	for _, f := range daftarFasilitas {
		fmt.Printf("%d. %s (Rp%.0f / orang)\n", f.ID, f.Nama, f.Harga)
	}
	inputFasilitas := bacaInput(reader, "Pilih nomor fasilitas (pisahkan dengan koma, misal: 1,3 atau ketik 0 jika tidak ada): ")

	var fasilitasTerpilih []Fasilitas
	if inputFasilitas != "0" && inputFasilitas != "" {
		pilihan := strings.Split(inputFasilitas, ",")
		for _, p := range pilihan {
			idF, err := strconv.Atoi(strings.TrimSpace(p))
			if err == nil {
				for _, f := range daftarFasilitas {
					if f.ID == idF {
						fasilitasTerpilih = append(fasilitasTerpilih, f)
					}
				}
			}
		}
	}

	// Input Margin Keuntungan Penyelenggara
	margin, err := strconv.ParseFloat(bacaInput(reader, "Masukkan Target Keuntungan Penyelenggara dalam % (misal: 15): "), 64)
	if err != nil || margin < 0 {
		margin = 15.0 // Default margin 15%
	}

	// Buat Objek Pemesanan & Eksekusi Perhitungan
	pesanan := Pemesanan{
		NamaPemesan:      nama,
		DestinasiDipilih: destinasiTerpilih,
		JumlahPeserta:    peserta,
		DurasiHari:       durasi,
		FasilitasDipilih: fasilitasTerpilih,
		PersenMargin:     margin,
	}

	pesanan.HitungBiaya()
	pesanan.CetakRincian()
}
