package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"example.com/bank/note"
)

func json_encoding() {
	noteTitle, noteContent := getNoteData()

	var newNote *note.Note
	newNote = note.NewNote(noteTitle, noteContent)
	fmt.Println("New Note created:", newNote)
	var note2 note.Note
	note2, err := note.New(noteTitle, noteContent)
	if err != nil {
		fmt.Println("Error creating note:", err)
		return
	}

	//fmt.Println("New Note created:", note2)
	note2.Display()
	err = note2.Save()
	if err != nil {
		fmt.Println("Error saving note:", err)
		return
	}
	fmt.Println("Note saved successfully.")

}
func getUserInput2(prompt string) string {
	var input string
	fmt.Printf("%v ", prompt)
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading input:", err)
		return ""
	}
	input = strings.TrimSuffix(input, "\n")
	input = strings.TrimSuffix(input, "\r")
	return input
}
func getNoteData() (string, string) {
	noteTitle := getUserInput2("Note title:")

	noteContent := getUserInput2("Note content:")

	return noteTitle, noteContent
}
