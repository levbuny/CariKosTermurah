package main

import "fmt"

func main() {
	var i, harga, jumlahKos int
	var termurah, termahal int
	var nomorMurah, nomorMahal int
	var nama string
	var selesai bool

	fmt.Println("===== CARI KOS TERMURAH DAN TERMAHAL =====")
	fmt.Print("Masukkan nama Anda (1 kata): ")
	fmt.Scan(&nama)

	fmt.Println("Halo", nama, "! Masukkan harga sewa kos per bulan (angka saja).")
	fmt.Println("Ketik 0 kapan saja untuk keluar.")

	i = 1
	jumlahKos = 0
	selesai = false

	for selesai == false {
		fmt.Print("Harga kos ", i, ": Rp ")
		fmt.Scan(&harga)

		for harga < 0 {
			fmt.Println("Error: harga tidak boleh minus. Coba lagi.")
			fmt.Print("Harga kos ", i, ": Rp ")
			fmt.Scan(&harga)
		}

		if harga == 0 {
			selesai = true
		} else {
			jumlahKos++

			if jumlahKos == 1 {
				termurah = harga
				nomorMurah = i
				termahal = harga
				nomorMahal = i
			} else {
				if harga < termurah {
					termurah = harga
					nomorMurah = i
				} else if harga > termahal {
					termahal = harga
					nomorMahal = i
				}
			}

			i++
		}
	}

	fmt.Println("")
	if jumlahKos == 0 {
		fmt.Println("Program selesai. Tidak ada data kos yang dimasukkan.")
	} else {
		fmt.Println("----- HASIL UNTUK", nama, "-----")
		fmt.Println("Total kos yang dicek:", jumlahKos)
		fmt.Println("Termurah: kos nomor", nomorMurah, "| Rp", termurah)
		fmt.Println("Termahal: kos nomor", nomorMahal, "| Rp", termahal)
	}
}
