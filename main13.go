package main

import "fmt"

// 1. Membuat Interface
type BisaBerjalan interface {
	Jalan()
}

// 2. Membuat Struct Manusia
type Manusia struct {
	Nama string
}

// 3. Membuat Struct Robot
type Robot struct {
	Kode string
}

// 4. Method Jalan untuk Manusia
func (m Manusia) Jalan() {
	fmt.Println(m.Nama, "sedang berjalan")
}

// 5. Method Jalan untuk Robot
func (r Robot) Jalan() {
	fmt.Println("Robot", r.Kode, "berjalan otomatis")
}

// 6. Fungsi yang menggunakan Interface
func Gerakkan(b BisaBerjalan) {
	b.Jalan()
}

// 7. Fungsi menggunakan Interface Kosong
func CetakData(data interface{}) {
	fmt.Println(data)
}

func main() {
	// Membuat objek Manusia dan Robot
	m := Manusia{Nama: "Andi"}
	r := Robot{Kode: "RX-01"}

	// Menggunakan Interface
	fmt.Println("=== MENGGUNAKAN INTERFACE ===")
	Gerakkan(m)
	Gerakkan(r)

	// Menggunakan Interface Kosong
	fmt.Println("\n=== INTERFACE KOSONG ===")
	CetakData("Belajar Golang")
	CetakData(100)
	CetakData(true)
}
