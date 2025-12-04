package main

import "fmt"

func main() {

	namaroti := [10]string{
		"Roti Tawar", "Roti Coklat", "Roti Keju", "Roti Strawberry", "Roti Sosis",
		"Roti Pizza", "Roti Kopi", "Roti Abon", "Donat Gula", "Air Putih"}
	harga := [10]int{
		10000, 15000, 15000, 15000, 15000, 15000, 15000, 15000, 5000, 5000}

	ulang := "y"
	for ulang == "y" {

		fmt.Println("=======================")
		fmt.Println("Hai Selamat Belanja di Toko Roti GrandIDN")
		fmt.Println("1. Lihat Menu roti")
		fmt.Println("2. Beli Roti")
		fmt.Println("3. Keluar Program")
		fmt.Println("=======================")
		fmt.Print("Pilih Menu : ")

		var menu int
		fmt.Scan(&menu)
		fmt.Println()

		if menu == 1 {
			fmt.Println()
		} else if menu == 2 {
			fmt.Println()
		} else if menu == 3 {
			fmt.Println()
		} else {
			fmt.Println("Pilihan tidak valid! Silakan pilih 1–3.")
		}

		if menu == 1 {

			fmt.Println("Datar Nama Roti")
			for i := 0; i < 10; i++ {
				fmt.Println(i+1, namaroti[i], "-", harga[i])
			}
			fmt.Println()

			var jawab string
			fmt.Print("Lanjut beli? (y/n): ")
			fmt.Scan(&jawab)
			fmt.Println()

			if jawab == "y" {
				menu = 2
			} else {
				fmt.Print("Kembali ke menu utama\n")
				fmt.Scan(&ulang)
				fmt.Println()
			}
		}

		if menu == 2 {

			var roti [100]int
			var jumlah [100]int
			banyak := 0

			fmt.Println("Beli Roti")
			fmt.Println("Daftar Nama Roti:")

			for i := 0; i < 10; i++ {
				fmt.Println(i+1, namaroti[i], "-", harga[i])
			}

			fmt.Println("Masukkan 0 jika tidak beli")
			fmt.Println()

			selesai := "tidak"
			for selesai == "tidak" {

				var pilih int
				fmt.Print("Nomor roti yg dipilih (0 = selesai): ")
				fmt.Scan(&pilih)

				if pilih == 0 {
					selesai = "iya"
				} else if pilih < 1 || pilih > 10 {
					fmt.Println("Menu tidak tersedia")
				} else {
					roti[banyak] = pilih
					fmt.Print("Jumlah: ")
					fmt.Scan(&jumlah[banyak])
					banyak++
				}
			}

			var total int

			if banyak == 0 {
				fmt.Print("Tidak ada roti yang dibeli.")
			} else {
				total = 0

				fmt.Println("-------------------------")
				fmt.Println("Struk Pembelian")

				for i := 0; i < banyak; i++ {
					roli := roti[i] - 1
					sub := harga[roli] * jumlah[i]
					fmt.Println(namaroti[roli], "x", jumlah[i], "=", sub)
					total += sub
				}
				diskon := 0
				if total > 100000 {
					diskon = total / 10
				}

				jumroli := 0
				for i := 0; i < banyak; i++ {
					jumroli += jumlah[i]
				}

				if jumroli%5 == 0 && jumroli != 0 {
					fmt.Println("Free 1 Donat Gula")
				}
				fmt.Println("-------------------------")
				fmt.Println("Total :", total)
				fmt.Println("Diskon:", diskon)
				fmt.Println("Bayar :", total-diskon)
				fmt.Println("-------Terimakasih-------")
				fmt.Println()
			}
			fmt.Println("Kembali ke menu utama? (y/n): ")
			fmt.Scan(&ulang)
			fmt.Println()
		}
		if menu == 3 {
			fmt.Println("Program Selesai.")
			ulang = "n"
		}
	}
}
