package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

var message string
var notesFolderPath string = "./notes/"

func main() {
	ClearConsole()

	for {
		fmt.Println(message)
		fmt.Println("\n--- CLI Notes Menu ---")
		fmt.Println("1. View Note Tree")
		fmt.Println("2. New Note")
		fmt.Println("3. New Folder")
		fmt.Println("4. Move item")
		fmt.Println("5. Delete Item")
		fmt.Println("0. Exit")

		userInput := strings.ToLower(ReadInput())

		ClearConsole()

		switch userInput {
		case "1", "View Note Tree", "nt":
			GetNoteTree()
		case "2", "new note", "nn":
			MakeNewNote()
		case "3", "new folder", "nf":
			message = "Implement new folder"
		case "4", "move item", "mi":
			MoveItem()
		case "5", "delete item", "di":
			message = "Implement delete item"
		case "0", "exit", "ee":
			os.Exit(0)
		default:
			message = "Invalid Command; Type h for full list of commands"
		}
	}
}

func GetNoteTree() {
	files := GetNoteContents()

	fmt.Println("Directory contents:")
	for _, file := range files {
		if file.IsDir() {
			fmt.Println("[DIR]", file.Name())
		} else {
			fmt.Println("[FILE]", file.Name())
		}
	}
	fmt.Println("Press enter to exit.")
	ReadInput()
	ClearConsole()
}

func GetNoteContents() []fs.DirEntry {
	files, err := os.ReadDir(notesFolderPath)

	if err != nil {
		log.Fatal(err)
	}

	return files

}

func MoveItem() {
	files := GetNoteContents()
	// Creates arrays to store the file and dir paths
	var contents []string
	var folders []string
	var child string
	for i, file := range files {
		if file.IsDir() {
			fmt.Println(i, "[DIR]", file.Name())
		} else {
			fmt.Println(i, "[FILE]", file.Name())
		}
		contents = append(contents, file.Name())
	}

	// Get userInput (int)
	fmt.Println("Which item")
	for {
		index, err := strconv.Atoi(ReadInput())
		if err != nil {
			fmt.Println("Please enter a valid number.")
			continue
		}
		if index >= 0 && index < len(contents) {
			child = contents[index]
		} else {
			fmt.Println("Index is out of range")
			continue
		}
		break
	}

	for i, file := range files {
		if file.IsDir() {
			fmt.Println(i, "[DIR]", file.Name())
			folders = append(folders, file.Name())
		}
	}
	parent := ReadInput()

	destination := parent + "/" + child
	fmt.Println(destination)
	// err := os.Rename(child, destination)

	// if err != nil {
	// 	fmt.Println("invalid file path")
	// }

}

func MakeNewNote() {
	message = "Enter a name for the new file or cancel to stop: "
	for {
		fmt.Println(message)
		userInput := ReadInput()
		fileName := userInput + ".txt"
		files := GetNoteContents()

		if strings.ToLower(userInput) == "cancel" {
			break
		}

		var validName bool = true
		for _, file := range files {
			if file.IsDir() {
				continue
			}
			if fileName == file.Name() {
				validName = false
			}
		}

		if validName {
			message = "note name valid, making new note..."
			filePath := notesFolderPath + fileName
			os.Create(filePath)
			break
		} else {
			message = "Invalid Name; Name already Taken; Please enter a different name:"
		}
	}
	ClearConsole()
	message = ""
	//os.WriteFile()
}

func ReadInput() string {

	reader := bufio.NewReader(os.Stdin)

	// Reads input including blank input
	userinput, _ := reader.ReadString('\n')

	// Trims newline character
	userinput = strings.TrimSpace(userinput)

	return userinput
}

func ClearConsole() {
	var clearCommand *exec.Cmd
	switch runtime.GOOS {
	case "linux", "darwin":
		clearCommand = exec.Command("clear")
	case "windows":
		clearCommand = exec.Command("cmd", "/c", "cls")
	default:
		fmt.Println("Unsupported platform!")
		return
	}
	clearCommand.Stdout = os.Stdout
	clearCommand.Run()
}
