package main
import "fmt"
func main() {
	var jam, jumlah, total, biaya int
	fmt.Scan(&jam)
	for jam != 0 {
		biaya = jam * 2000
		if jam >= 5 {
			biaya -= 2000
		}
		total += biaya
		jumlah++
		fmt.Scan(&jam)
	}
	fmt.Println(jumlah, total)
}

// Program Parkir
// Kamus
// 	Jam, jumlah, total, biaya : integer

// Algoritma
// 	input (jam)
// 	while jam != 0 do
// 		biaya <- jam * 2000
// 		if jam >= 5 then
// 			biaya = biaya – 2000
// 		endif
// 		total <- total + biaya
// 		jumlah <- jumlah + 1
// 		input (jam)
// 	endwhile

// 	output (jumlah, total)
// endprogram