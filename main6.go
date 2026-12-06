package main

import "fmt"

func main() {
	// Operator Aritmatika
	a := 10
	b := 3

	fmt.Println("Operator Aritmatika")
	fmt.Println("Penjumlahan:", a+b)
	fmt.Println("Pengurangan:", a-b)
	fmt.Println("Perkalian:", a*b)
	fmt.Println("Pembagian:", a/b)
	fmt.Println("Modulus:", a%b)

	// Operator Perbandingan
	x := 5
	y := 7

	fmt.Println("\nOperator Perbandingan")
	fmt.Println("Sama dengan:", x == y)
	fmt.Println("Tidak sama dengan:", x != y)
	fmt.Println("Lebih besar:", x > y)
	fmt.Println("Lebih kecil:", x < y)
	fmt.Println("Lebih besar/sama dengan:", x >= y)
	fmt.Println("Lebih kecil/sama dengan:", x <= y)

	// Operator Logika
	c := true
	d := false

	fmt.Println("\nOperator Logika")
	fmt.Println("AND:", c && d)
	fmt.Println("OR:", c || d)
	fmt.Println("NOT:", !c)
}
