package main
import "fmt"
func main() {
    var bilangan, pangkat int
    var hasil int
    var i int
	fmt.Scan(&bilangan, &pangkat)
	hasil = 1
    for i = 1; i <= pangkat; i++{
		hasil = hasil * bilangan
	}
	fmt.Println(hasil)
}