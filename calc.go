package main

import "fmt"

func main() {
	for {
		fmt.Print("Введите два числа: ")
		var first, second float64
		_, err1 := fmt.Scanf("%f %f", &first, &second)
		if err1 != nil {
			fmt.Println("Неверный формат ввода переменных")
			continue
		}
		var oper string
		fmt.Print("Введите операцию +, -, *, /: ")
		_, err2 := fmt.Scanln(&oper)
		if err2 != nil {
			continue
		}
		if oper != "+" && oper != "-" && oper != "*" && oper != "/" {
			fmt.Println("Неверная команда")
			continue
		} else {
			switch oper {
			case "+":
				fmt.Println("Результат:", first+second)
			case "-":
				fmt.Println("Результат:", first-second)
			case "*":
				fmt.Println("Результат:", first*second)
			case "/":
				if second != 0 {
					fmt.Println("Результат:", first/second)
				} else {
					fmt.Println("Деление на ноль!")
				}
			}
			fmt.Println()
		}
		fmt.Println("Хотите выйти?: Y/n")
		var ans string
		fmt.Scanln(&ans)
		if ans == "y" {
			break
		} else {
			continue
		}
	}
}
