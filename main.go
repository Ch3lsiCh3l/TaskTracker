package main

import (
	"TaskTracker/functions"
	"bufio"
	"fmt"
	"os"
)

func main() {
	if err := functions.CheckTaskFile(); err != nil {
		fmt.Printf("Ошибка при создании файла: %v\n", err)
		return
	}
	functions.Help()
	scan := bufio.NewScanner(os.Stdin)
	exit := false
	for {
		if exit {
			return
		}
		func() {
			defer func() {
				if err := recover(); err != nil {
					fmt.Printf("Паника: %v\n", err)
				}
			}()
			fmt.Print("Введите вашу команду: ")
			scan.Scan()
			if err := scan.Err(); err != nil {
				fmt.Printf("Ошибка: %v\n", err)
				return
			}
			line := scan.Text()
			command, lineWithoutCommand, err := functions.CommandSplit(line)
			if err != nil {
				fmt.Printf("Ошибка обработки запроса: %v\n", err)
				return
			}
			switch command {
			case "HELP":
				functions.Help()
			case "ADD":
				functions.Add(lineWithoutCommand)
			case "DELETE":
				functions.Delete(lineWithoutCommand)
			case "UPDATE":
				functions.Update(lineWithoutCommand)
			case "MARK":
				functions.Mark(lineWithoutCommand)
			case "LIST":
				functions.List(lineWithoutCommand)
			case "EXIT":
				fmt.Println("До новых встреч!")
				exit = true
			}
		}()
	}
}
