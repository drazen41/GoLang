package main

import (
	"fmt"

	"example.com/bank/note"
)

func json_encoding() {
	noteTitle, noteContent, err := getNoteData()
	if err != nil {
		fmt.Println("Error getting note data:", err)
		return
	}
	var newNote *note.Note
	newNote = note.NewNote(noteTitle, noteContent)
	fmt.Println("New Note created:", newNote)
	var note2 note.Note
	note2 = note.New(noteTitle, noteContent)
	fmt.Println("New Note created:", note2)

}
func getUserInput2(prompt string) (string, error) {
	var input string
	fmt.Print(prompt)
	_, err := fmt.Scanln(&input)
	if err != nil {
		return "", err
	}
	return input, nil
}
func getNoteData() (string, string, error) {
	noteTitle, err := getUserInput2("Note title:")
	if err != nil {
		fmt.Println("Error getting user input:", err)
		return "", "", err
	}
	noteContent, err := getUserInput2("Note content:")
	if err != nil {
		fmt.Println("Error getting user input:", err)
		return "", "", err
	}
	return noteTitle, noteContent, nil
}
