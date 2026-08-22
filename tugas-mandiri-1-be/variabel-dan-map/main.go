package main

import "fmt"

func main() {
	// 1. Deklarasi Variabel dengan Tipe Berbeda

	var nama string = "Zelvia Rani" 	// string
	var umur int = 22 // int
	// float64 → menyimpan bilangan desimal
	// short declaration (:=) → tipe otomatis dideteksi dari nilai 3.95
	ipk := 3.95
	aktif := true // bool

	// slice - urutan data bertipe sama (disini []string)
	// slice bisa ditambah/dikurangi panjangnya (tidak seperti array)
	hobi := []string{"Membaca", "Coding"}

	fmt.Println(nama, umur, ipk, aktif, hobi)

	// 2. Map: Menyimpan Data Mahasiswa
	mahasiswa := make(map[string]float64)

	// Menambah data ke map -> syntax: map[key] = value
	mahasiswa["Zelvia"] = 95.5
	mahasiswa["Citra"] = 87.2
	mahasiswa["Febri"] = 90.9
	fmt.Println("Isi map setelah ditambah:", mahasiswa)

	// 3. Membaca Data dengan Pengecekan Keberadaan (comma-ok idiom)
	// Saat membaca map, Go mengembalikan dua nilai:
	//   - value -> nilai yang ditemukan (0 jika tidak ada)
	//   - ok    -> boolean, true jika key ada, false jika tidak

	// Key "Zelvia" ada di map
	nilaiZelvia, ada := mahasiswa["Zelvia"]
	if ada {
		fmt.Printf("\nZelvia: %.2f (ada di map)\n", nilaiZelvia)
	} else {
		fmt.Println("\nZelvia belum punya nilai")
	}

	// Key "Rani" tidak ada di map -> ok akan bernilai false
	nilaiRani, ada := mahasiswa["Rani"]
	if ada {
		fmt.Printf("Rani: %.2f (ada di map)\n", nilaiRani)
	} else {
		fmt.Println("Rani belum punya nilai")
	}

	// 4. Menghapus Data dari Map
	// delete(map, key) -> menghapus pasangan key-value dari map
	delete(mahasiswa, "Febri")
	fmt.Println("Isi map setelah hapus 'Febri':", mahasiswa)

	// 5. Menelusuri Seluruh Isi Map 
	// for key, value := range map -> loop melalui semua pasangan key-value
	// Urutan iterasi map TIDAK dijamin sama setiap kali program dijalankan

	for nama, nilai := range mahasiswa {
		fmt.Printf("%s: %.2f\n", nama, nilai)
	}
}

