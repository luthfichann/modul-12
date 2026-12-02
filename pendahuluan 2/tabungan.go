package main
import "fmt"
func main() {
	var target, jumlahHari, tabung, totalTabungan int
	
	fmt.Scan(&target)
	for totalTabungan < target{
		fmt.Scan(&tabung)
		totalTabungan += tabung
		jumlahHari++
	}
	fmt.Println(jumlahHari, totalTabungan)
}

// Program tabungan
// Kamus
// 	target, jumlahHari, tabung, totalTabungan : integer
// Algoritma
// 	input(target)
// 	while totalTabungan < target do
// 		input(tabung)
// 		totalTabungan <- totalTabungan + tabung
// 		jumlahHari <- jumlahHari + 1
// 	endwhile

// 	output(jumlahHari, totalTabungan)
// endprogram