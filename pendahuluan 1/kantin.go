package main
import "fmt"
func main() {
	var harga int 
	var jumlahMakanan, totalSebelumDiskon, totalPembayaran int
	var diskon int 
	
	fmt.Scan(&harga)

	for harga != 0 {
		totalSebelumDiskon += harga
		jumlahMakanan++
		fmt.Scan(&harga)
	}
	if totalSebelumDiskon >= 100000 {
		diskon = totalSebelumDiskon / 10
		totalPembayaran = totalSebelumDiskon - diskon
	} else {
		totalPembayaran = totalSebelumDiskon
	}
	fmt.Println(jumlahMakanan, totalSebelumDiskon, totalPembayaran)
}

// Program kantin
// Kamus
// 	harga : integer
// 	jumlahMakanan, totalSebelumDiskon, totalPembayaran : integer
// 	diskon : integer
// Algoritma
// 	input(harga)
// 	while harga != 0 do
// 		totalSebelumDiskon <- totalSebelumDiskon + harga
// 		jumlahMakanan <- jumlahMakanan + 1
// 		input(harga)
// 	endwhile

// 	if totalSebelumDiskon >= 100000 then
// 		diskon <- totalSebelumDiskon div 10
// 		totalPembayaran <- totalSebelumDiskon - diskon
// 	else
// 		totalPembayaran <- totalSebelumDiskon
// 	endif
// 	output(jumlahMakanan, totalSebelumDiskon, totalPembayaran)
// endprogram
