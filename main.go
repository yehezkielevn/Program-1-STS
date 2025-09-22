package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	// Nama file input
	inputFile := "data.txt"

	// Baca file input
	numbers, err := readNumbersFromFile(inputFile)
	if err != nil {
		fmt.Printf("Error membaca file %s: %v\n", inputFile, err)
		return
	}

	// Urutkan angka dari kecil ke besar
	sort.Ints(numbers)

	// Buat nama file output
	outputFile := strings.TrimSuffix(inputFile, ".txt") + "_sorted.txt"

	// Simpan hasil ke file output
	err = saveNumbersToFile(outputFile, numbers)
	if err != nil {
		fmt.Printf("Error menyimpan file %s: %v\n", outputFile, err)
		return
	}

	fmt.Printf("Berhasil mengurutkan %d angka dari %s ke %s\n", len(numbers), inputFile, outputFile)
}

// Fungsi untuk membaca angka dari file
func readNumbersFromFile(filename string) ([]int, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var numbers []int
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue // Skip baris kosong
		}

		num, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("tidak bisa mengkonversi '%s' ke angka: %v", line, err)
		}

		numbers = append(numbers, num)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return numbers, nil
}

// Fungsi untuk menyimpan angka ke file
func saveNumbersToFile(filename string, numbers []int) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	for _, num := range numbers {
		_, err := writer.WriteString(fmt.Sprintf("%d\n", num))
		if err != nil {
			return err
		}
	}

	return nil
}
