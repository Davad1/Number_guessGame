package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"goland-ninja/basic/game"
	"github.com/fatih/color"
)


func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		game.PrintMenu()

		difficulty, err := game.ReadInt(reader)
		if err != nil {
			fmt.Println("Вы ввели неверную сложность.")
			continue
		}

		maxNumber, maxAttempts, ok := game.GetSettings(difficulty)
		if !ok {
			fmt.Println("Вы выбрали неверную сложность.")
			return
		}

		a := rand.Intn(maxNumber) + 1
		color.Green("Диапазон 1-%v. Попыток: %v", maxNumber, maxAttempts)

		previousDiff := -1

		for attempts := 1; attempts <= maxAttempts; attempts++ {
			fmt.Print("Введите ваше предположение: ")

			guess, err := game.ReadInt(reader)
			if err != nil {
				fmt.Println("Вы ошиблись, введите число")
				attempts--
				continue
			}

			diff := guess - a
			if diff < 0 {
				diff = -diff
			}

			var way string

			if guess < a {
				way = "Число больше вашего предположения."
			}

			if guess > a {
				way = "Число меньше вашего предположения."
			}

			game.PrintTemperature(diff, way)
			game.PrintWarmerColder(diff, previousDiff)

			previousDiff = diff

			if guess == a {
				color.Green("Поздравляем! Вы угадали число!")
				game.SaveResult(true, attempts)
				break
			}

			if attempts == maxAttempts {
				color.Red("К сожалению, вы не угадали число.")
				color.Red("Правильный ответ был: %v", a)
				game.SaveResult(false, attempts)
				break
			}
		}

		if !game.AskPlayAgain(reader) {
			fmt.Println("Спасибо за игру!")
			return
		}
	}
}