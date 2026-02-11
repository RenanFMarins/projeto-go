package main
import "fmt"

func main() {

	variavel := 10
	abc(&variavel)
	fmt.Println(variavel)
}


func abc(a *int) int {
	*a =200
	return *a
}