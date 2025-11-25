package main 

import "fmt"

func main() {
	var angka [5]int
	angka[0] = 10
	angka[0] = 20
	angka[0] = 30
	angka[0] = 40
	angka[0] = 50

	fmt.Println("Array angka:", angka)
	fmt.Println("Panjang array:", len(angka))
	
	buah := [3]string{"apel", "pisang", "mangga"}
	fmt.Println("\nIsi array buah:", buah)
}