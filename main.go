
package main

import "fmt"

func main() {
    var saldo int = 0
    var nominal int
    var pilihan int = 0

    for pilihan != 4 {
        fmt.Println("\n================================")
        fmt.Println("     KEUANGAN MAHASISWA")
        fmt.Println("================================")
        fmt.Println("1. Tambah Pemasukan")
        fmt.Println("2. Tambah Pengeluaran")
        fmt.Println("3. Lihat Saldo")
        fmt.Println("4. Keluar")
        fmt.Println("--------------------------------")
        fmt.Print("Pilih menu: ")
        fmt.Scan(&pilihan)

        if pilihan == 1 {
            fmt.Print("Masukkan pemasukan: Rp ")
            fmt.Scan(&nominal)

            if nominal > 0 {
                saldo = saldo + nominal
                fmt.Println("Pemasukan berhasil ditambahkan!")
            } else {
                fmt.Println("Nominal tidak valid!")
            }

        } else if pilihan == 2 {
            fmt.Print("Masukkan pengeluaran: Rp ")
            fmt.Scan(&nominal)

            if nominal <= 0 {
                fmt.Println("Nominal tidak valid!")
            } else if nominal > saldo {
                fmt.Println("Saldo tidak mencukupi!")
            } else {
                saldo = saldo - nominal
                fmt.Println("Pengeluaran berhasil dicatat!")
            }

        } else if pilihan == 3 {
            fmt.Println("\n================================")
            fmt.Println("       SALDO SAAT INI")
            fmt.Println("================================")
            fmt.Println("Saldo: Rp", saldo)

        } else if pilihan == 4 {
            fmt.Println("Terima kasih telah menggunakan program!")

        } else {
            fmt.Println("Pilihan tidak valid!")
        }
    }
}
