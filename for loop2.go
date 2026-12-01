package main
import "fmt"
func main() {
	var n int
	var i int
	var hasil int = 1
	fmt.Scan(&n)
	for i = 1; i <= n; i++ {
		hasil *= int(i)
	}
	fmt.Println(hasil)
}

/*
program faktorial
kamus
    n, i : integer
    hasil : integer
algoritma
    read(n)
    hasil <- 1
    for i <- 1 to n do
        hasil <- hasil * i
    endfor
    write(hasil)
endprogram
*/