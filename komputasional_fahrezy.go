//package main //
//
//import (
//	"fmt"
//)

//func main() {
//	var fxy , x, y float64//

//	// Input
//	fmt.Print("Masukkan nilai x dan y")
//	fmt.Scan(&x, &y)
//	// Hitung f(x, y)
//	fxy = 1/(3*math.Pow(x, 2)+10) + 10*y + 7
//	// Output
//	fmt.Print(fxy)
//}

//soal komputasional nomor 2

//package main//

//import (
//	"fmt"
//	"math"
//)//

//func main() {
//	var fx, x float64
//	fmt.Print("masukkan nilai x")
//	fmt.Scan(&x)
//	fx = (math.Pow(x, 3) + 3*x) / (math.Pow(x, 4) - 3*math.Pow(x, 2) + 4)
//	fmt.Print(fx)
//}

//soal komputasional nomor 3

//package main//

//import (
//	"fmt"
//)//

//func main() {
//	var x, d1, d2, d3 int
//	fmt.Print("masukkan nilai x")
//	fmt.Scan(&x)
//	d1 = x / 100
//	d2 = (x / 10) % 10
//	d3 = x % 10
//	fmt.Print(d1, d2, d3)
//}

// Soal Komputasional 1 Permukaan Bola
//func main() {
//	var hasil, r float64
//	fmt.Print("Masukkan nilai r untuk menghitung lingkaran :")
//	fmt.Scan(&r)
//	hasil = 4.0 * (22.0 / 7) * (math.Pow(r, 2))
//	fmt.Print("Nilai untuk keliling lingkaran adalah :", hasil)
//}

// Soal Komputasional 2 Digit Ganda
//func main() {
//	var nilai, d1, d2 int
//	fmt.Print("Masukkan nilai : ")
//	fmt.Scan(&nilai)
//	d1 = nilai / 10
//	d2 = nilai % 10
//	fmt.Printf("%v%v%v", d1, nilai, d2)
//}

// Soal Komputasional 3 Kapital
//func main() {
//	var huruf = 7
//	var huruf1 = 'Z'
//	var huruf2 = 'g'
//	fmt.Println(huruf, unicode.IsUpper(rune(huruf)))
//	fmt.Println(huruf1, unicode.IsUpper(rune(huruf1)))
//	fmt.Println(huruf2, unicode.IsUpper(rune(huruf2)))
//}

// Soal Komputasional 4 Energi
//.func main() {
//.	var cc, E0, c, E1 int
//.	fmt.Println("Masukkan sumber energi (E0), kapasitas energi dari baterai (c) dan energi tersisa (E1): ")
//.	fmt.Scan(&E0, &c, &E1)
//.	cc = (E0 - E1) / c
//.	fmt.Print("Energi (cc) yang digunakan pada baterai sebesar : ", cc)
//.}

// SISTEM MANAJEMEN PERPUSTAKAAN SEDEARHANA (CLI) TELKOM UNIVERSITY JAKARTA
// ---------------------------------------------
// IDENTITAS KELOMPOK
// KELAS : S1TI-KJ-01
// ANGGOTA KELOMPOK :
// 1. Muhammad Fahrezy Azra (103062500068)
// 2. Raden Dimas Nugroho (103062500066)
// 3. Muhammad Naza Putra Maitara (103062500067)
// 4. Vicky Alexander (103062500041)
// 5. Habibur Rahman Faqih (103062500057)
// ---------------------------------------------
package main

import (
	"fmt"
)

// Buku adalah struktur data untuk merepresentasikan satu entitas buku
type Buku struct {
	Judul   string
	Penulis string
	Tahun   int
	Status  string // "Tersedia" atau "Dipinjam"
}

func inisialisasiBuku() []Buku {
	return []Buku{
		{"Laskar Pelangi", "Andrea Hirata", 2005, "Tersedia"},
		{"Bumi Manusia", "Pramoedya", 1980, "Tersedia"},
		{"The Great Gatsby", "F. Scott Fitzgerald", 1925, "Tersedia"},
		{"Filosofi Kopi", "Dewi Lestari", 2006, "Dipinjam"},
		{"Pengenalan Pemrograman Komputer", "Jubilee Enterprise", 2015, "Tersedia"},
		{"Pengantar 15 Bahasa Pemrograman Terbaik Di Masa Depan", "Muhammad Wali dkk", 2023, "Tersedia"},
		{"Logika Algoritma dan Pemrograman Dasar", "Ema Utami", 2019, "Dipinjam"},
		{"Dasar-dasar Teknik Informatika", "Novega Pratama", 2020, "Tersedia"},
		{"Algoritma dan Pemrograman", "Rinaldi Munir", 2018, "Tersedia"},
		{"Rekayasa Perangkat Lunak", "Roger S. Pressman", 2015, "Tersedia"},
	}
}

func tampilkanBuku(buku []Buku) {
	fmt.Println("\n--- Daftar Buku ---")
	for i, b := range buku {
		fmt.Printf("%d. %s\n", i+1, b.Judul)
		fmt.Printf("   Penulis : %s\n", b.Penulis)
		fmt.Printf("   Tahun   : %d\n", b.Tahun)
		fmt.Printf("   Status  : %s\n", b.Status)
		fmt.Println("--------------------------")
	}
}

func main() {
	buku := inisialisasiBuku()
	var menu int

	for {
		fmt.Println("\n===== SISTEM PERPUSTAKAAN SEDERHANA =====")
		fmt.Println("1. Tampilkan Daftar Buku")
		fmt.Println("2. Pinjam Buku")
		fmt.Println("3. Kembalikan Buku")
		fmt.Println("4. Keluar")
		fmt.Print("Pilih menu : ")
		fmt.Scan(&menu)

		switch menu {

		case 1:
			tampilkanBuku(buku)

		case 2:
			tampilkanBuku(buku)
			var pilih int
			fmt.Print("Masukkan nomor buku yang ingin dipinjam: ")
			fmt.Scan(&pilih)

			if pilih < 1 || pilih > len(buku) {
				fmt.Println("Nomor buku tidak valid.")
				break
			}

			if buku[pilih-1].Status == "Tersedia" {
				buku[pilih-1].Status = "Dipinjam"
				fmt.Println("Buku berhasil dipinjam!")
			} else {
				fmt.Println("Buku sedang dipinjam.")
			}

		case 3:
			tampilkanBuku(buku)
			var pilih int
			fmt.Print("Masukkan nomor buku yang ingin dikembalikan: ")
			fmt.Scan(&pilih)

			if pilih < 1 || pilih > len(buku) {
				fmt.Println("Nomor buku tidak valid.")
				break
			}

			if buku[pilih-1].Status == "Dipinjam" {
				buku[pilih-1].Status = "Tersedia"
				fmt.Println("Buku berhasil dikembalikan!")
			} else {
				fmt.Println("Buku tidak sedang dipinjam.")
			}
		case 4:
			fmt.Println("Program selesai. Terima kasih.")
			return

		default:
			fmt.Println("Menu tidak valid.")
		}
	}
}
