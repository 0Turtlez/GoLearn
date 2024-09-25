package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

var userInput string
var score int

type SaveData struct {
	Score int `json:"score"`
}

func main() {

	ClearConsole()
	saveData := LoadDataFromJSON()
	score = saveData.Score
	fmt.Printf("Loaded saved score: %d\n", score)

	game()
	fmt.Println("Thanks for playing!")
}

func game() {
	for {
		fmt.Println(score)

		userInput := ReadInput()

		if userInput == "" {
			ClearConsole()
			score++
			continue
		}

		if userInput == "h" || userInput == "help" {
			ClearConsole()
			fmt.Println("-------------------------------------")
			fmt.Println("Type h or help for list of commands")
			fmt.Println("Type s or store to open store")
			fmt.Println("Type e or exit to open store")
			fmt.Println("-------------------------------------")
		}

		if userInput == "e" || userInput == "exit" {
			saveData := SaveData{
				Score: score,
			}
			SaveDataToJSON(saveData)
			break
		}

		if userInput == "s" || userInput == "shop" {
			ClearConsole()
			Shop()
		}
	}
}

func Shop() {
	for {
		// print shop details
		fmt.Println("Welcome to shop!")
		// Read Userinput
		userInput = ReadInput()

		// poccess userinput
		if userInput == "" {
			ClearConsole()
		}
		// poccess userinput
		if userInput == "e" || userInput == "exit" {
			ClearConsole()
			break
		}
	}
}

func ReadInput() string {

	reader := bufio.NewReader(os.Stdin)

	// Read the input including blank input
	userInput, _ := reader.ReadString('\n')

	// Trim newline characters
	userInput = strings.TrimSpace(userInput)

	return userInput
}

func LoadDataFromJSON() SaveData {
	// Open Json
	file, err := os.Open("data.json")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return SaveData{}
	}
	defer file.Close()

	// Make blank save data instance
	var saveData SaveData

	// Create a JSON decoder and decodes into SaveDate struct
	decoder := json.NewDecoder(file)
	err = decoder.Decode(&saveData)
	if err != nil {
		fmt.Println("Error decoding JSON:", err)
		return SaveData{}
	}

	return saveData
}

func SaveDataToJSON(saveData SaveData) {
	// Create JSON
	file, err := os.Create("data.json")
	if err != nil {
		fmt.Println("Error creating file:", err)
		return
	}
	defer file.Close()

	// Create new encoder and saves data
	encoder := json.NewEncoder(file)
	err = encoder.Encode(saveData)
	if err != nil {
		fmt.Println("Error encoding JSON:", err)
	}

	fmt.Println("Data successfully saved")
}

func ClearConsole() {
	var clearCommand *exec.Cmd
	switch runtime.GOOS {
	case "linux", "darwin":
		clearCommand = exec.Command("clear") // Unix/Linux/MacOS command
	case "windows":
		clearCommand = exec.Command("cmd", "/c", "cls") // Windows command
	default:
		fmt.Println("Unsupported platform!")
		return
	}

	clearCommand.Stdout = os.Stdout
	clearCommand.Run()
}
