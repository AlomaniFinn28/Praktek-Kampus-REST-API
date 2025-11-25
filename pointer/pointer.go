package main

import "fmt"

func main() {
    // Deklarasi variabel
    angka := 10
    fmt.Println("Nilai awal:", angka)

    // Membuat pointer yang menunjuk ke variabel angka
    ptr := &angka
    fmt.Println("Alamat memori:", ptr)
    fmt.Println("Nilai melalui pointer:", *ptr)

    // Mengubah nilai melalui pointer
    *ptr = 20
    fmt.Println("Nilai setelah diubah:", angka)
}
