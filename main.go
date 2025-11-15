package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Введите название книги:")
	_ = scanner.Scan()
	name := scanner.Text()
	fmt.Println(name, "- лучшая книга!")
}
