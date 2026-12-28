package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	var i, harga, jumlahKos int
	var termurah, termahal int
	var nomorMurah, nomorMahal int
	var nama, teksHarga string
	var selesai, inputValid bool
	var err error

	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("===== CARI KOS TERMURAH DAN TERMAHAL =====")
	for nama == "" {
		fmt.Print("Masukkan nama Anda: ")
		if !scanner.Scan() {
			return
		}
		nama = strings.TrimSpace(scanner.Text())
		if nama == "" {
			fmt.Println("Error: nama tidak boleh kosong. Coba lagi.")
		}
	}

	fmt.Println("Halo " + nama + "! Masukkan harga sewa kos per bulan (angka saja).")
	fmt.Println("Ketik 0 kapan saja untuk keluar.")

	i = 1
	jumlahKos = 0
	selesai = false

	for selesai == false {
		inputValid = false
		for inputValid == false {
			fmt.Print("Harga kos ", i, ": Rp ")
			if !scanner.Scan() {
				harga = 0
				inputValid = true
			} else {
				teksHarga = strings.TrimSpace(scanner.Text())
				harga, err = strconv.Atoi(teksHarga)
				if err != nil {
					fmt.Println("Error: harga harus berupa angka bulat. Coba lagi.")
				} else if harga < 0 || strings.HasPrefix(teksHarga, "-") {
					fmt.Println("Error: harga tidak boleh minus. Coba lagi.")
				} else {
					inputValid = true
				}
			}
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
