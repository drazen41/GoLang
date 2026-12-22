package main

import (
	"fmt"

	"example.com/bank/note"
	"example.com/bank/todo"
)

type Saver interface {
	Save() error
}
type Displayer interface {
	Display()
}

// type outputtable interface {
// 	Display()
// 	Save() error
// }

type outputtable interface {
	Displayer
	Saver
}

func saveData(data Saver) error {
	err := data.Save()
	if err != nil {
		return fmt.Errorf("failed to save data: %w", err)

	}
	fmt.Println("Saving data succeeded")
	return nil
}
func interfaces() {
	title, content := getNoteData()
	note, err := note.New(title, content)
	if err != nil {
		fmt.Println("Error creating note:", err)
		return
	}
	fmt.Println("New note created:", note)
	//note.Display()

	todoText := getToDoData()
	newToDo, err := todo.New(todoText)
	if err != nil {
		fmt.Println("Error creating ToDo:", err)
		return
	}
	fmt.Println("New ToDo created:", newToDo)
	//newToDo.Display()
	/* err = newToDo.Save()
	if err != nil {
		fmt.Println("Error saving ToDo:", err)
		return
	}
	fmt.Println("ToDo saved successfully.") */
	// saveData(note)
	// saveData(newToDo)
	err = outputData(note)
	if err != nil {
		fmt.Println("Error outputting note:", err)
		return
	}
	err = outputData(newToDo)
	if err != nil {
		fmt.Println("Error outputting ToDo:", err)
		return
	}
	printSomething(12.12)
	printSomething("Hello, World!")

	addsomethingInt := addSomething(5, 10)
	fmt.Println("Result of addSomething with int:", addsomethingInt)

	addsomethingFloat := addSomething(3.14, 2.71)
	fmt.Println("Result of addSomething with float64:", addsomethingFloat)

	addsomethingString := addSomething("Hello, ", "World!")
	fmt.Println("Result of addSomething with string:", addsomethingString)

}

func getToDoData() string {

	return getUserInput2("ToDo content:")
}
func outputData(data outputtable) error {
	data.Display()
	return saveData(data)
}
func printSomething(value interface{}) {
	typedValue, ok := value.(float64)
	if ok {
		fmt.Println("Float64 value:", typedValue)
	} else {
		fmt.Println("Not a float64 value")
	}
	switch v := value.(type) {
	case int:
		fmt.Println("Integer value:", v)
	case string:
		fmt.Println("String value:", v)
	default:
		fmt.Println("Unknown type")
	}

}
func addSomething[T int | float64 | string](a, b T) T {
	return a + b
}
