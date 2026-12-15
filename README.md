# Keuangan Mahasiswa

Program sederhana berbasis Command Line Interface (CLI) yang dikembangkan menggunakan bahasa pemrograman Go (Golang) untuk membantu mahasiswa mencatat pemasukan dan pengeluaran serta memantau saldo keuangan.

## Anggota
- Fadhlan Aghnatan - 110022600116
- Muhammad Afgan Taufik Azahran - 110022600160
- Muhammad Afnan Yasir Alkautsar - 110022600103

## Deskripsi

Keuangan Mahasiswa merupakan mini project yang bertujuan untuk membantu mahasiswa mengelola keuangan sehari-hari melalui terminal. Program ini memungkinkan pengguna untuk menambahkan pemasukan, mencatat pengeluaran, dan melihat saldo yang tersedia.

Project ini dibuat sebagai penerapan konsep dasar pemrograman menggunakan bahasa Go.

## Fitur

- **Tambah Pemasukan:** Menambahkan nominal uang ke saldo.
- **Tambah Pengeluaran:** Mengurangi saldo berdasarkan nominal pengeluaran.
- **Lihat Saldo:** Menampilkan jumlah saldo yang tersedia.
- **Validasi Input:** Memeriksa nominal agar tidak bernilai nol atau negatif.
- **Validasi Saldo:** Mencegah pengeluaran melebihi saldo yang tersedia.
- **Keluar Program:** Mengakhiri aplikasi.

## Teknologi

- Bahasa Pemrograman: Go (Golang)
- Antarmuka: Command Line Interface (CLI)
- Package: `fmt`

## Struktur Project

```text
keuangan-mahasiswa/
│
├── docs/
│   └── flowchart.png
│
└── main.go
```

## Cara Menjalankan

**1. Clone Repository**

```bash
git https://github.com/Fdhlnn/keuangan-mahasiswa.git
```

**2. Masuk ke Folder Project**

```bash
cd keuangan-mahasiswa
```

**3. Jalankan Program**

```bash
go run main.go
```

## Flowchart

Berikut merupakan flowchart yang menggambarkan alur kerja
program Keuangan Mahasiswa.

![Flowchart Keuangan Mahasiswa](docs/flowchart.png)


## Kamus Data

| Variabel | Tipe Data | Keterangan |
|---|---|---|
| `saldo` | Integer | Menyimpan jumlah saldo keuangan mahasiswa, dengan nilai awal 0. |
| `nominal` | Integer | Menyimpan nominal pemasukan atau pengeluaran yang dimasukkan pengguna. |
| `pilihan` | Integer | Menyimpan pilihan menu yang dimasukkan pengguna (1–4). |

## Pseudocode

Berikut merupakan pseudocode dari program Keuangan Mahasiswa:

```text
START

    saldo = 0
    pilihan = 0

    WHILE pilihan != 4 DO

        OUTPUT menu
        INPUT pilihan

        IF pilihan == 1 THEN
            OUTPUT "Masukkan pemasukan"
            INPUT nominal

            IF nominal > 0 THEN
                saldo = saldo + nominal
                OUTPUT "Pemasukan berhasil ditambahkan!"
            ELSE
                OUTPUT "Nominal tidak valid!"
            END IF

        ELSE IF pilihan == 2 THEN
            OUTPUT "Masukkan pengeluaran"
            INPUT nominal

            IF nominal <= 0 THEN
                OUTPUT "Nominal tidak valid!"
            ELSE IF nominal > saldo THEN
                OUTPUT "Saldo tidak mencukupi!"
            ELSE
                saldo = saldo - nominal
                OUTPUT "Pengeluaran berhasil dicatat!"
            END IF

        ELSE IF pilihan == 3 THEN
            OUTPUT "Saldo Saat Ini"
            OUTPUT saldo

        ELSE IF pilihan == 4 THEN
            OUTPUT "Terima kasih telah menggunakan program!"

        ELSE
            OUTPUT "Pilihan tidak valid!"
        END IF

    END WHILE

END
```

## Tampilan Menu

```text
================================
     KEUANGAN MAHASISWA
================================
1. Tambah Pemasukan
2. Tambah Pengeluaran
3. Lihat Saldo
4. Keluar
--------------------------------
Pilih menu:
```

## Konsep Pemrograman

Konsep dasar pemrograman Go yang diterapkan dalam project ini meliputi:

- Variabel dan tipe data integer.
- Input dan output menggunakan `fmt`.
- Percabangan menggunakan `if`, `else if`, dan `else`.
- Perulangan menggunakan `for`.
- Operator aritmatika untuk menghitung saldo.
- Validasi input menggunakan percabangan.

## Catatan

- Saldo awal program adalah Rp0.
- Nominal pemasukan dan pengeluaran menggunakan bilangan bulat.
- Pengeluaran tidak dapat dilakukan jika saldo tidak mencukupi.
- Data hanya disimpan selama program berjalan dan akan kembali ke saldo awal ketika program dijalankan ulang.

## Informasi Project

**Mata Kuliah:** Berpikir Komputasional dan Pengenalan Pemrograman

**Program Studi:** S1 Teknologi Informasi

**Tahun Akademik:** 2026/2027

---

Project ini dibuat sebagai bagian dari tugas mini project mata kuliah Berpikir Komputasional dan Pengenalan Pemrograman.
