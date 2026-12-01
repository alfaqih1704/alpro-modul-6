package main
import "fmt"
func main() {
	var i, n, tabung_awal, kenaikan, total, penambahan int
	fmt.Scan(&n, &tabung_awal, &kenaikan)
	total = tabung_awal
	penambahan = kenaikan
	for i = 1; i <= n; i++ {
		total = total + penambahan
		penambahan = penambahan + kenaikan
	}
	fmt.Print(total)
}	