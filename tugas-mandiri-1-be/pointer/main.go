package main

import "fmt"

func swap(a, b *int) {
	*a, *b = *b, *a
}

func updateSlice(s *[]string, newItem string) {
	*s = append(*s, newItem)
}

func ubahNilaiTanpaPointer(x int) {
	x = 999
}

func ubahNilaiDenganPointer(x *int) {
	*x = 999
}

func main() {
	a, b := 1, 2
	swap(&a, &b)
	fmt.Println("setelah swap:", a, b)

	daftar := []string{"Zelvia", "Saputri"}
	updateSlice(&daftar, "Febrianti")
	fmt.Println("setelah updateSlice:", daftar)

	// Perbandingan pass by value vs pass by pointer
	fmt.Println("\n Perbandingan :")

	// a. Pass by value
	x := 10
	fmt.Println("sebelum pass by value: x =", x)
	ubahNilaiTanpaPointer(x)
	fmt.Println("setelah pass by value: x =", x) // tetap 10

	// b. Pass by pointer
	y := 10
	fmt.Println("\nsebelum pass by pointer: y =", y)
	ubahNilaiDenganPointer(&y)
	fmt.Println("setelah pass by pointer: y =", y) // berubah jadi 999
}