package main
import "fmt"
func main() {
	var status string
	var durasi int
	var jumlahBadai, totalDurasi int

	fmt.Scan(&status, &durasi)

	for status == "Storm" {
		jumlahBadai++
		totalDurasi += durasi
		fmt.Scan(&status, &durasi)
	}
	fmt.Println("Total Storm =", jumlahBadai)
	fmt.Println("Total Duration =", totalDurasi, "minutes")
}

// Program Planet
// Kamus
// 	status : string
// 	durasi, jumlahBadai, totalDurasi : integer
// Algoritma
// 	input (status, durasi)
// 	while status == “Storm” do
// 		jumlahBadai <- jumlahBadai + 1
// 		totalDurasi <- totalDurasi + durasi
// 		input (status, durasi)
// 	endwhile

// 	output ("Total Storm =", jumlahBadai)
// 	output ("Total Duration =", totalDurasi, "minutes")
// endprogram