// Using reflection to modify a struct val
package main

import (
	"fmt"
	"reflect"
)

type Player struct {
	Name  string
	Level int
}

// Do not try this at home...
func UpdateStruct(obj interface{}) {
	// 1. obj is an interface{} holding a pointer.
	// We need the Value of the pointer.
	v := reflect.ValueOf(obj)

	// 2. Check if it's a pointer. If not, we can't change it!
	if v.Kind() != reflect.Ptr {
		fmt.Println("Error: Pass a pointer to modify values!")
		return
	}

	// 3. .Elem() gets the actual struct the pointer points to.
	// This makes the value "settable."
	structVal := v.Elem()

	// 4. Modify fields by name
	nameField := structVal.FieldByName("Name")
	if nameField.IsValid() && nameField.CanSet() {
		nameField.SetString("Super Sensei")
	}

	levelField := structVal.FieldByName("Level")
	if levelField.IsValid() && levelField.CanSet() {
		levelField.SetInt(9001)
	}
}

func main() {
	p := Player{Name: "Newbie", Level: 1}
	fmt.Printf("Before: %+v\n", p)

	// pass a pointer to modify
	UpdateStruct(&p)

	fmt.Printf("After:  %+v\n", p)
}
