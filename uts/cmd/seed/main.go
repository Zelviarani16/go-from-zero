package main

import (
	"context"
	"fmt"
	"log"

	"github.com/joho/godotenv"

	"siakad-mini/database"
	"siakad-mini/helper"
)

func main() {
	_ = godotenv.Load()

	ctx := context.Background()
	pool, err := database.NewPool(ctx)
	if err != nil {
		log.Fatalf("gagal terhubung ke database: %v", err)
	}
	defer pool.Close()

	adminHash, _ := helper.HashPassword("admin12345")
	_, err = pool.Exec(ctx,
		`INSERT INTO users (email, password, role) VALUES ($1, $2, 'admin')
		 ON CONFLICT (email) DO NOTHING`,
		"admin@siakad.ac.id", adminHash)
	if err != nil {
		log.Fatalf("gagal seed admin: %v", err)
	}
	fmt.Println("Admin: admin@siakad.ac.id / admin12345")

	prodiList := []string{"Teknik Informatika", "Sistem Informasi", "Teknik Komputer"}
	ipkPool := []float64{3.80, 3.50, 3.20, 3.05, 2.95, 2.70, 2.55, 2.50, 2.30, 2.00}

	for i := 1; i <= 20; i++ {
		nim := fmt.Sprintf("2024%08d", i)
		email := fmt.Sprintf("mhs%02d@siakad.ac.id", i)
		nama := fmt.Sprintf("Mahasiswa Uji %02d", i)
		prodi := prodiList[i%len(prodiList)]
		angkatan := 2021 + (i % 4)
		ipk := ipkPool[i%len(ipkPool)]

		hash, _ := helper.HashPassword(nim)

		var userID int
		err = pool.QueryRow(ctx,
			`INSERT INTO users (email, password, role) VALUES ($1, $2, 'mahasiswa')
			 ON CONFLICT (email) DO UPDATE SET email = EXCLUDED.email
			 RETURNING id`,
			email, hash,
		).Scan(&userID)
		if err != nil {
			log.Fatalf("gagal seed user mahasiswa %d: %v", i, err)
		}

		_, err = pool.Exec(ctx,
			`INSERT INTO students (user_id, nim, nama, prodi, angkatan, ipk_terakhir)
			 VALUES ($1, $2, $3, $4, $5, $6)
			 ON CONFLICT (nim) DO NOTHING`,
			userID, nim, nama, prodi, angkatan, ipk)
		if err != nil {
			log.Fatalf("gagal seed student %d: %v", i, err)
		}
	}
	fmt.Println("20 mahasiswa dibuat. Password tiap akun = NIM masing-masing.")

	courses := []struct {
		kode, nama           string
		sks, semester, kuota int
	}{
		{"MK001", "Algoritma dan Pemrograman", 3, 1, 40},
		{"MK002", "Struktur Data", 3, 2, 35},
		{"MK003", "Basis Data", 3, 3, 35},
		{"MK004", "Pemrograman Web", 3, 4, 30},
		{"MK005", "Jaringan Komputer", 2, 4, 30},
		{"MK006", "Rekayasa Perangkat Lunak", 3, 5, 25},
		{"MK007", "Keamanan Informasi", 3, 6, 25},
		{"MK008", "Kecerdasan Buatan", 3, 6, 20},
		{"MK009", "Manajemen Proyek TI", 2, 7, 20},
		{"MK010", "Topik Khusus (Kuota Terbatas)", 2, 7, 1},
	}
	for _, co := range courses {
		_, err = pool.Exec(ctx,
			`INSERT INTO courses (kode_mk, nama_mk, sks, semester, kuota)
			 VALUES ($1, $2, $3, $4, $5)
			 ON CONFLICT (kode_mk) DO NOTHING`,
			co.kode, co.nama, co.sks, co.semester, co.kuota)
		if err != nil {
			log.Fatalf("gagal seed course %s: %v", co.kode, err)
		}
	}
	fmt.Println("10 mata kuliah dibuat (MK010 sengaja kuota=1 untuk uji kuota penuh).")
}
