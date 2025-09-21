package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("Welcome to the TO DO List CLI app!")
	fmt.Println()
	fmt.Println("Enter your command (create, read, update, delete, exit):")

	enter := true
	doings := []string{}
	command := ""
	for enter != false {
		fmt.Scanln(&command)
		switch command {
		case "create":
			fmt.Println("Enter task name: ")
			read := bufio.NewScanner(os.Stdin)
			read.Scan()
			input := read.Text()
			input = strings.TrimSpace(input)
			if input == "" {
				fmt.Println("Input is empty.")
				continue
			}
			doings = append(doings, input)
		case "read":
			for index, item := range doings {
				fmt.Printf("%d. %s\n", index+1, item)
			}
		case "update":
			fmt.Println("Enter task to update")
			read1 := bufio.NewScanner(os.Stdin)
			read1.Scan()
			task := read1.Text()
			task = strings.TrimSpace(task)
			flag := 0
			for i := 0; i < len(doings); i++ {
				if doings[i] == task {
					flag = 1
					fmt.Println("Enter new task name")
					normal_len := false
					for !normal_len {
						read2 := bufio.NewScanner(os.Stdin)
						read2.Scan()
						new_task_name := read2.Text()
						new_task_name = strings.TrimSpace(new_task_name)
						if len(new_task_name) >= 3 {
							normal_len = true
							doings[i] = new_task_name
							break
						} else {
							fmt.Println("Длина меньше 3")
						}
					}
				}
			}
			if flag == 0 {
				fmt.Println("Нет такой записи")
			}
		case "delete":
			fmt.Println("Enter task to delete")
			read1 := bufio.NewScanner(os.Stdin)
			read1.Scan()
			task := read1.Text()
			task = strings.TrimSpace(task)
			flag := 0
			for i := 0; i < len(doings); i++ {
				if doings[i] == task {
					doings = append(doings[:i], doings[i+1:]...)
					flag = 1
					break
				}
			}
			if flag == 0 {
				fmt.Println("Такого задания нет")
			}
		case "exit":
			fmt.Println("Exit program")
			break

		default:
			fmt.Println("Invalid command! Try again")
		}

	}
}
