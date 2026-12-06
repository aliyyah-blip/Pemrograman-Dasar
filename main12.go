package main

import "fmt"

// 1. Membuat Struct
type Mahasiswa struct {
	Nama string
	Umur int
}

// 2. Method sederhana
func (m Mahasiswa) Perkenalan() {
	fmt.Printf("Halo, nama saya %s dan umur saya %d tahun\n", m.Nama, m.Umur)
}

// 3. Method dengan Return Value
func (m Mahasiswa) TahunLahir(tahunSekarang int) int {
	return tahunSekarang - m.Umur
}

// 4. Value Receiver
func (m Mahasiswa) UbahNama(namaBaru string) {
	m.Nama = namaBaru
}

// 5. Pointer Receiver
func (m *Mahasiswa) UbahNamaPointer(namaBaru string) {
	m.Nama = namaBaru
}

func main() {

	// Membuat objek Mahasiswa
	mhs := Mahasiswa{
		Nama: "Adit",
		Umur: 20,
	}

	// Memanggil Method sederhana
	fmt.Println("=== METHOD SEDERHANA ===")
	mhs.Perkenalan()

	// Memanggil Method Return Value
	fmt.Println("\n=== METHOD RETURN VALUE ===")
	fmt.Println("Tahun lahir:", mhs.TahunLahir(2026))

	// Menggunakan Value Receiver
	fmt.Println("\n=== VALUE RECEIVER ===")
	mhs.UbahNama("Budi")
	fmt.Println("Nama setelah value receiver:", mhs.Nama)

	// Menggunakan Pointer Receiver
	fmt.Println("\n=== POINTER RECEIVER ===")
	mhs.UbahNamaPointer("Santi")
	fmt.Println("Nama setelah pointer receiver:", mhs.Nama)
}
