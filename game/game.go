package game

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
	"encoding/json"
	"os"
	"time"

	"github.com/fatih/color"
)

type Result struct {
	Date   string    `json:"date"`
	Win    bool      `json:"win"`
	Attempts int       `json:"attempts"`
}

func SaveResult(win bool, attempts int) {
	result := Result{
		Date:     time.Now().Format("2006-01-02 15:04:05"),
		Win:      win,
		Attempts: attempts,
	}

	var results []Result

	data, err := os.ReadFile("results.json")
	if err == nil {
		json.Unmarshal(data, &results)
	}

	results = append(results, result)

	data, err = json.MarshalIndent(results, "", "  ")
	if err != nil {
		fmt.Println("Ошибка JSON:", err)
		return
	}

	err = os.WriteFile("results.json", data, 0644)
	if err != nil {
		fmt.Println("Ошибка записи файла:", err)
	}
}

func ReadInt(reader *bufio.Reader) (int, error) {
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	return strconv.Atoi(input)
}

func PrintMenu() {
	fmt.Println("Игра 'Угадай число' началась!")
	fmt.Println("Выберите сложность")
	color.Green("1. Легкая - 1-50, 15 попыток")
	color.Yellow("2. Средняя - 1-100, 10 попыток")
	color.Red("3. Сложная - 1-200, 5 попыток")
}

func GetSettings(difficulty int) (int, int, bool) {
	if difficulty == 1 {
		return 50, 15, true
	}

	if difficulty == 2 {
		return 100, 10, true
	}

	if difficulty == 3 {
		return 200, 5, true
	}

	return 0, 0, false
}

func PrintTemperature(diff int, way string) {
	if diff < 5 {
		color.Red("Горячо! %v", way)
	} else if diff < 20 {
		color.Yellow("Тепло! %v", way)
	} else if diff < 50 {
		color.Cyan("Прохладненько! %v", way)
	} else {
		color.Blue("Холодно! %v", way)
	}
}

func PrintWarmerColder(diff, previousDiff int) {
	if previousDiff == -1 {
		return
	}

	if diff < previousDiff {
		color.Yellow("Теплее!")
	} else if diff > previousDiff {
		color.Cyan("Холоднее!")
	} else {
		color.Yellow("Так же тепло.")
	}
}

func AskPlayAgain(reader *bufio.Reader) bool {
	fmt.Print("Сыграть еще раз? 1-да, 2-нет: ")

	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	return input == "1"
}
