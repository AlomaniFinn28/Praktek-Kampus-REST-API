package main

import "fmt"

func main() {
	// Array integer
	var arrInt [5]int
	arrInt[0] = 10
	arrInt[1] = 20
	arrInt[2] = 30
	arrInt[3] = 40
	arrInt[4] = 50

	// Tampilkan seluruh array
	fmt.Println("Data dalam Array:", arrInt)

	// Sub-array dari array integer
	subArrInt := arrInt[1:3]
	fmt.Println("Sub array:", subArrInt)

	// Cara 3: Inisialisasi langsung
	buah := []string{"Apel", "Jeruk", "Mangga"}
	fmt.Println("\nSlice buah:", buah)

	// Menambah elemen dengan append
	buah = append(buah, "Pisang")
	buah = append(buah, "Durian", "Semangka")
	fmt.Println("Setelah append:", buah)

	// Iterasi slice
	fmt.Println("\nIterasi slice:")
	for i, nama := range buah {
		fmt.Printf("%d. %s\n", i+1, nama)
	}

	// Menghapus elemen (contoh: hapus index 2)
	buah = append(buah[:2], buah[3:]...) // ([:index], [index+1:]…)
	fmt.Println("\nSetelah hapus index 2:", buah)
}
