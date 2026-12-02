package main
import "fmt"
func main(){
	var berat, total, jumlah int
	for jumlah < 3 && total < 50 {
		fmt.Scan(&berat)
		total += berat
		jumlah++
	}
	if total >= 50 {
		fmt.Println(jumlah, total, "Target Tercapai")
	} else {
		fmt.Println(jumlah, total, "Target Belum Tercapai")
	}
}

// Program Paket
// Kamus
// 	Berat, total, jumlah : integer
// Algoritma
// 	While jumlah < 3 and total < 50 do
// 		input (berat)
// 		total <- total + berat
// 		jumlah <- jumlah + 1
// 	endwhile
// 	if total >= 50 then
// 		output (jumlah, total, “Target Tercapai”)
// 	else
// 		output(jumlah, total, “Target Belum Tercapai”)
// 	endif
// endprogram