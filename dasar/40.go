package main

import "fmt"

type Address struct {
	City, Province, Country string
}

func main() {
	angka1 := 1
	angka2 := &angka1

	alamat1 := Address{
		City:     "Palembang",
		Province: "Sumatera Selatan",
		Country:  "Indonesia",
	}

	alamat2 := Address{
		City:     "Medan",
		Province: "Sumatera Utara",
		Country:  "Indonesia",
	}

	alamat3 := &alamat1
	alamat4 := &alamat2
	fmt.Println(angka1)
	fmt.Println(angka2)
	fmt.Println(*alamat3)
	fmt.Println(alamat4)
}
