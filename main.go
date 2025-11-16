/*
	* Author: Zachary Fowler
	* Version: 1.0.0
	* Date: 2025-11-11
	* This file calculates the area of a circle
	*/

package main

import "fmt"

func main() {
	// Assign given number to variable, and assign constant
	var radius float32 = 5.6
	const PI float32 = 3.14

	// INPUT - None

	// PROCESS 
	// calculate area of circle
	var area float32 = PI * radius * radius

	// OUTPUT
	// display the results 
	fmt.Println("The area of a circle with the radius of 5.6 cm is", area, "cm².")

	fmt.Println("\nDone.")
	}