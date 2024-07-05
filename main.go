package main

import (
	"fmt"
	"os"
)

const Size = 9 // Size of the container

func main() {
	var containerBox [][]int // Initialize a 2D array to hold the sudoko grid
	input := os.Args[1:]     // Read the args from user

	if len(input) != 9 { // Check if the input length is invalid
		fmt.Println("Error")
	} else {
		// converts the strings into integers
		for i := 0; i < len(input); i++ {
			temp := []rune(input[i]) // Convert input string to a slice of runes
			row := make([]int, Size) // create a new row for the Sudoko grid
			for j := 0; j < len(input[i]); j++ {
				if temp[j] == '.' { // If the character is '.', convert the cell to 0
					row[j] = 0
				} else if temp[j] >= '1' && temp[j] <= '9' { // If the string is between '1' and '9'
					num := int(temp[j]) - 48 // Convert the character to an integer
					row[j] = num             // Set the cell to the integer value
				}
			}
			containerBox = append(containerBox, row) // Append the row to the containerBox grid
		}

		// Solve the sudoko  using the containerBox grid
		if solveSudoku(containerBox) {
			printContainerBox(containerBox) // If solved, print the solved sudoko
		} else {
			fmt.Println("Error") // If not solved, print "Error"
		}
	}
}

// Function to print the Sudoku container
func printContainerBox(containerBox [][]int) {
	for row := 0; row < Size; row++ {
		for col := 0; col < Size; col++ {
			if col != 0 {
				fmt.Print(" ") // Print space between numbers
			}
			fmt.Print(containerBox[row][col]) // Print each number in the sudoku grid
		}
		fmt.Println() // new line after each row
	}
}

// checks if a number exists in the same row
func isInRow(containerBox [][]int, num int, row int) bool {
	for i := 0; i < Size; i++ {
		if containerBox[row][i] == num {
			return true
		}
	}
	return false
}

// checks if a number exists in the same column
func isInColumn(containerBox [][]int, num int, col int) bool {
	for i := 0; i < Size; i++ {
		if containerBox[i][col] == num {
			return true
		}
	}
	return false
}

// checks if a number exists in the box
func isInBox(containerBox [][]int, num int, row int, col int) bool {
	startRow := row - row%3 // Calculate the first row index of the box
	startCol := col - col%3 // Calculate the first column index of the box

	for i := startRow; i < startRow+3; i++ {
		for j := startCol; j < startCol+3; j++ {
			if containerBox[i][j] == num {
				return true
			}
		}
	}
	return false
}

// checks if placing a number in a cell is valid
func isValidMove(containerBox [][]int, num int, row int, col int) bool {
	return !isInRow(containerBox, num, row) && // Check if the number is not in the same row
		!isInColumn(containerBox, num, col) && // Check if the number is not in the same column
		!isInBox(containerBox, num, row, col) // Check if the number is not in the same box
}

// solves the Sudoku puzzle using backtracking algorithm
func solveSudoku(containerBox [][]int) bool {
	for row := 0; row < Size; row++ {
		for col := 0; col < Size; col++ {
			if containerBox[row][col] == 0 {
				for num := 1; num <= Size; num++ { // Try placing numbers from 1 to 9 in the cell
					if isValidMove(containerBox, num, row, col) {
						containerBox[row][col] = num // Place the number in the cell

						if solveSudoku(containerBox) {
							return true // Recursion to solve the sudoku puzzle
						} else {
							containerBox[row][col] = 0 // resets the cell if the puzzle cannot be solved
						}
					}
				}
				return false // Return false if no valid number can be placed
			}
		}
	}
	return true // Return true if the sudoko is solved
}
