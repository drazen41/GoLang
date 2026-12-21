package main

import "fmt"

func pointers() {
	age := 32

	agePointer := &age
	fmt.Println("Age Pointer:", agePointer)
	fmt.Println("Age Pointer Value:", *agePointer)

	//fmt.Println("Age:", age)
	//adultYears := getAdultYears(agePointer)
	//fmt.Println("Adult Years:", adultYears)
	getAdultYears(agePointer)
	fmt.Println(age)

}

func getAdultYears(age *int) {
	//return *age - 18
	*age = *age - 18
	//return *age
}
