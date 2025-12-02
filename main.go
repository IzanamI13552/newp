package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	var name string

	fmt.Println("Введите ваше имя: ")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	name = scanner.Text()

	file, err := os.OpenFile("user.txt", os.O_RDWR|os.O_CREATE, 0666)
	if err != nil {
		log.Fatal(err)
		return
	}
	defer file.Close()
	_, err = file.WriteString(name)
	if err != nil {
		log.Fatalf("Ошибка записи %v", err)
		return
	}
	fmt.Println("Сохранено")

	reader, err := os.Open("user.txt")
	if err != nil {
		log.Fatalf("Ошибка чтения файла %v", err)
		return
	}
	defer reader.Close()

	filescanner := bufio.NewScanner(reader)
	i := 1
	for filescanner.Scan() {
		fmt.Printf("%d, %s\n", i, filescanner.Text())
		i++
	}
	if err := filescanner.Err(); err != nil {
		fmt.Println("Ошибка при чтении:", err)
	}

}
