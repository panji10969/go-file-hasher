package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	// 1. mendefenisikan flag CLI
	filepath := flag.String("file", "", "Path ke file yang akan dihitung hash SHA256-nya")

	// parsing flag dari command line
	flag.Parse()

	// 2. validasi input file
	if *filepath == "" {
		fmt.Println("Error: Argumen -file wajib diisi.")
		fmt.Println("Usage:")
		flag.PrintDefaults()
		os.Exit(1)
	}

	err := calculateHash(*filepath)
	if err != nil {
		log.Fatalf("Gagal menghitung hash: %v", err)
	}
}

func calculateHash(path string) error{
	// 1. buka file
	file, err:= os.Open(path)
	if err != nil {
		// os.Open akan menganmbil error jika file tidak ditemukan atau izin ditolak
		return fmt.Errorf("tidak dapat membuka file: %w", err)
	}
	// pastikan file ditutup setelah fungsi selesai (sangat penting)
	defer file.Close()

	// 2. siapkan hasher
	hasher := sha256.New()

	// 3. salin isi file ke hasher
	// io.Copy adalah cara paling efesien
	_, err = io.Copy(hasher, file)
	if err != nil {
		return	fmt.Errorf("gagal menyalin data file ke hasher: %w", err)
	}

	// 4. dapatkan hasil hash dan konversi ke format string hex
	hashInBytes := hasher.Sum(nil)
	hashString := hex.EncodeToString(hashInBytes)

	// 5. menampilkan hasilnya
	fmt.Printf("\n--- Hasil Hash ---\n")
	fmt.Printf("File: %s\n", path)
	fmt.Printf("SHA256: %s\n", hashString)
	fmt.Printf("-------------------\n")

	return nil
}