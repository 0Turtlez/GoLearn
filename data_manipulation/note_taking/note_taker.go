/*
it seems lik this is a little choatic so lets clean it up a bit
Here is the workflow / segments that work for me. Im not even going to
look at the coode, just but down what the chunking should look like

 - Have a main menu that lead to the other features of the app
 - Note Tree Gets all of the files in the current directory
 - New Note it makes a new note in the current directory
 - New folder it makes a new folder in the current directory
 - Move item it moves a selected item from a list then offers a
	directory to put it in, if no directory backwards of forwards displays
	error that says no path found
 - Delete note, provides a list of the notes in the directory and deletes
	the selected note
 - Exit closes the program
 - Open note opens the note to be edited

I really dont want to add much more to this because, this is starting to look
like an actual project rather than pactice, so lets organize then get after
it

*/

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
		OpenCommandMenu()
	}
}

func OpenCommandMenu() {
	fmt.Println(message)
	fmt.Println("\n--- CLI Notes Menu ---")
	fmt.Println("1. Open Note")
	// fmt.Println("2. Change Note Directory")
	fmt.Println("3. View Note Tree")
	fmt.Println("4. New Note")
	// fmt.Println("5. New Folder")s
	// fmt.Println("6. Move item")
	fmt.Println("7. Delete Item")
	fmt.Println("0. Exit")

	userInput := strings.ToLower(ReadInput())

	ClearConsole()

	switch userInput {
	case "1", "open note", "on":
		OpenNote()
		break
	// case "2", "change note directory", "nd":
	// 	ChangeCurrentDirectory()
	// 	break
	case "3", "View Note Tree", "nt":
		GetNoteTree()
		break
	case "4", "new note", "nn":
		MakeNewNote()
		break
	// case "5", "new folder", "nf":
	// 	MakeNewFolder()
	// 	break
	// case "6", "move item", "mi":
	// 	MoveItem()
	// 	break
	case "7", "delete item", "di":
		DeleteItem()
		break
	case "0", "exit", "ee":
		os.Exit(0)
		break
		// case "h", "help":
		// 	OpenHelpMenu()
		// 	return
		// default:
		// 	message = "Invalid Command; Type h for full list of commands"
		// 	break
	}
}

func OpenNote() {
	for {
		ClearConsole()

		var file string
		files := GetNoteContents()
		var contents []string

		// List files and populate contents array
		for i, file := range files {
			if !file.IsDir() { // Skip directories
				fmt.Println(i, "[FILE]", file.Name())
				contents = append(contents, file.Name())
			}
		}

		// Prompt user to select a file by number
		fmt.Println("Enter the number corresponding to the file you would like to edit, or type 'cancel' to stop: ")

		userInput := ReadInput()

		if strings.ToLower(userInput) == "cancel" {
			break
		}

		index, err := strconv.Atoi(userInput)
		if err != nil || index < 0 || index >= len(contents) {
			fmt.Println("Invalid input. Please enter a valid number.")
			continue
		}

		// Get the selected file name
		file = contents[index]

		// Clear console and show the selected file name
		ClearConsole()
		fmt.Println("Opening file:", file)

		// Open the file with the appropriate editor based on OS
		var openCommand *exec.Cmd
		switch runtime.GOOS {
		case "linux", "darwin":
			openCommand = exec.Command("nano", notesFolderPath+file) // Use "nano" to open on Linux/macOS
		case "windows":
			openCommand = exec.Command("notepad", notesFolderPath+file) // Use "notepad" for Windows
		default:
			fmt.Println("Unsupported platform!")
			return
		}

		// Set the output of the command to standard output
		openCommand.Stdout = os.Stdout
		openCommand.Stdin = os.Stdin
		openCommand.Stderr = os.Stderr

		// Run the command and wait for it to finish
		err = openCommand.Run()
		if err != nil {
			fmt.Printf("Failed to open file: %v\n", err)
		}

		break
	}
}

// func ChangeCurrentDirectory() {
// 	return
// }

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

/*func MakeNewFolder() {
	message = "Enter a name for the new folder or cancel to stop: "
	for {
		fmt.Println(message)
		userInput := ReadInput()
		dirName := userInput
		files := GetNoteContents()

		if strings.ToLower(userInput) == "cancel" {
			break
		}

		var validName bool = true
		for _, file := range files {
			if !file.IsDir() {
				continue
			}
			if dirName == file.Name() {
				validName = false
			}
		}

		if validName {
			message = "Folder name valid, making new folder..."
			filePath := notesFolderPath + dirName
			os.Mkdir(filePath, 0755)
			break
		} else {
			message = "Invalid Name; Name already Taken; Please enter a different name:"
		}
	}
	ClearConsole()
	message = ""
}*/

/*func MoveItem() {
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
	message = "Moved" + child + " to " + parent + " destination: " + destination
	err := os.Rename(child, destination)

	if err != nil {
		fmt.Println("invalid file path")
	}
	ClearConsole()
}*/

func DeleteItem() {

	files := GetNoteContents()
	var contents []string
	for i, file := range files {
		if file.IsDir() {
			fmt.Println(i, "[File]", file.Name())
		} else {
			fmt.Println(i, "[FILE]", file.Name())
		}
		contents = append(contents, file.Name())
	}

	message = "Enter a name for the an item to delete or cancel to stop: "
	for {
		fmt.Println(message)
		userInput := ReadInput()

		if strings.ToLower(userInput) == "cancel" {
			break
		}

		// Checks if input is a valid number
		index, err := strconv.Atoi(userInput)
		if err != nil || index < 0 || index >= len(contents) {
			fmt.Println("Please enter a valid number.")
			continue
		}
		message = "File name valid, removing item..."

		fileName := contents[index]
		filePath := notesFolderPath + fileName

		err = os.Remove(filePath)
		if err != nil {
			message = "Error removing file: " + err.Error()
		} else {
			message = "File removed successfully."
		}
		break
	}
	ClearConsole()
}

// func OpenHelpMenu() {
// 	return
// }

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

func GetNoteContents() []fs.DirEntry {
	files, err := os.ReadDir(notesFolderPath)

	if err != nil {
		log.Fatal(err)
	}

	return files
}
