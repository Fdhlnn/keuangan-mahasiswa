# Keuangan Mahasiswa

Program sederhana berbasis Command Line Interface (CLI) yang dikembangkan menggunakan bahasa pemrograman Go (Golang) untuk membantu mahasiswa mencatat pemasukan dan pengeluaran serta memantau saldo keuangan.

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