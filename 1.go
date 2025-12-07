package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Nhap ten nguoi choi so 1: ")
	scanner.Scan()
	name1 := scanner.Text()
	x := rand.Intn(10)
	y := rand.Intn(10)
	z := rand.Intn(10)
	fmt.Printf("La bai 1: %d\n", x)
	fmt.Printf("La bai 2: %d\n", y)
	fmt.Printf("La bai 3: %d\n", z)
	sum1 := x + y + z
	fmt.Printf("Diem: %d\n", sum1)

	fmt.Print("Nhap ten nguoi choi so 2: ")
	scanner.Scan()
	name2 := scanner.Text()
	x1 := rand.Intn(10)
	y1 := rand.Intn(10)
	z1 := rand.Intn(10)
	fmt.Printf("La bai 1: %d\n", x1)
	fmt.Printf("La bai 2: %d\n", y1)
	fmt.Printf("La bai 3: %d\n", z1)
	sum2 := x1 + y1 + z1
	fmt.Printf("Diem: %d\n", sum2)

	if sum1 > sum2 {
		fmt.Println("Nguoi thang cuoc la: ", name1)
	} else if sum2 > sum1 {
		fmt.Println("Nguoi thang cuoc la: ", name2)
	} else if sum1 == sum2 {
		fmt.Println("Ket qua hoa.")
	}
}
