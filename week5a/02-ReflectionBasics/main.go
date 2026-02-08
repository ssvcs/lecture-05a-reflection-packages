// Demonstration of reflection basics in Go
package main

import (
	"fmt"
	"reflect"
)

type SecretAgent struct {
	ID    int
	Alias string
}

// InspectAny takes an empty interface, which is the "entry point" for reflection
func InspectAny(i interface{}) {
	// 1. Getting the Type and Value from the Interface "box"
	t := reflect.TypeOf(i)
	v := reflect.ValueOf(i)

	fmt.Println("----------------------------------------------")
	fmt.Printf("INTERFACE VALUE: %v\n", i)

	// 2. TYPE vs KIND
	// Type is the specific definition; Kind is the underlying primitive category
	fmt.Printf("REFLECT TYPE:   %s\n", t.Name())
	fmt.Printf("REFLECT KIND:   %s\n", t.Kind())

	// 3. Logic based on KIND (Safety Check)
	switch v.Kind() {
	case reflect.Struct:
		fmt.Printf("Detail: This struct has %d fields:\n", v.NumField())
		for j := 0; j < v.NumField(); j++ {
			fName := t.Field(j).Name
			fType := t.Field(j).Type
			fVal := v.Field(j)
			fmt.Printf("  -> Field: %-8s | Type: %-8s | Value: %v\n", fName, fType, fVal)
		}
	case reflect.Int, reflect.Float64:
		fmt.Println("Detail: This is a numeric primitive.")
	default:
		fmt.Println("Detail: This is a type we aren't specifically handling.")
	}
}

func main() {
	// Test 1: A Struct
	bond := SecretAgent{ID: 007, Alias: "James Bond"}
	InspectAny(bond)

	// Test 2: A primitive (custom type)
	type SkillLevel int
	var myLevel SkillLevel = 99
	InspectAny(myLevel)

	// 4. DEMONSTRATING THE DANGER (Runtime vs Build-time)
	fmt.Println("\n--- THE DANGER ZONE ---")
	// The compiler won't stop this, but it will PANIC because
	// we are calling a Struct-only method on an Integer Kind.
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("RECOVERED FROM PANIC: %v\n", r)
			fmt.Println("Reason: Attempted to call .NumField() on a non-struct.")
		}
	}()

	v := reflect.ValueOf(myLevel)
	_ = v.NumField() // Triggering a panic manually for demo
}
