package main

import "fmt"

// 1. Membuat Struct
type Alamat struct {
	Kota  string
	Jalan string
}

type Mahasiswa struct {
	Nama   string
	Umur   int
	Aktif  bool
	Alamat Alamat
}

// 2. Fungsi untuk mengubah umur menggunakan pointer
func ubahUmur(m *Mahasiswa) {
	m.Umur = 25
}

func main() {

	// 3. Membuat variabel dari Struct
	fmt.Println("=== STRUCT ===")

	var mhs1 Mahasiswa
	mhs1.Nama = "Budi"
	mhs1.Umur = 20
	mhs1.Aktif = true

	fmt.Println("Mahasiswa 1:", mhs1)

	// 4. Struct Literal
	mhs2 := Mahasiswa{
		Nama:  "Ani",
		Umur:  22,
		Aktif: false,
	}

	fmt.Println("\n=== STRUCT LITERAL ===")
	fmt.Println("Nama:", mhs2.Nama)
	fmt.Println("Umur:", mhs2.Umur)
	fmt.Println("Aktif:", mhs2.Aktif)

	// 5. Struct di dalam Struct
	mhs3 := Mahasiswa{
		Nama: "Citra",
		Umur: 21,
		Alamat: Alamat{
			Kota:  "Bandung",
			Jalan: "Jl. Merdeka",
		},
	}

	fmt.Println("\n=== STRUCT DI DALAM STRUCT ===")
	fmt.Println("Nama:", mhs3.Nama)
	fmt.Println("Kota:", mhs3.Alamat.Kota)
	fmt.Println("Jalan:", mhs3.Alamat.Jalan)

	// 6. Pointer ke Struct
	fmt.Println("\n=== POINTER KE STRUCT ===")

	mhs4 := Mahasiswa{
		Nama: "Doni",
		Umur: 20,
	}

	fmt.Println("Umur sebelum diubah:", mhs4.Umur)

	ubahUmur(&mhs4)

	fmt.Println("Umur setelah diubah:", mhs4.Umur)
}
