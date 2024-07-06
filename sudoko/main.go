package main

import (
    "fmt"
    "os"

    "strconv"

    "github.com/01-edu/z01"
)

const N = 9

func a() {
    var sudoku [N][N]int
    if len(os.Args[1:]) != N {
        fmt.Println("Error")
        return
    } else {
        sudoku = StrtoInt(os.Args[1:])
    }

    if solveSudoku(&sudoku) {
        printGrid(sudoku)
    } else {
        fmt.Println("Error")
    }
}

func StrtoInt(StrArr []string) [N][N]int {
    var sudoku [N][N]int
    for i := 0; i < len(StrArr); i++ {
        for j := 0; j < len(StrArr[1]); j++ {
            // if dot then add a zero
            if StrArr[i][j] == '.' {
                sudoku[i][j] = 0
            } else if StrArr[i][j] <= '9' && StrArr[i][j] >= '0' {
                // if number convert string to int then add to 2D array
                sudoku[i][j], _ = strconv.Atoi(string(StrArr[i][j]))
            }
        }
    }
    return sudoku
}

func printGrid(sudoku [N][N]int) {
    for i := 0; i < N; i++ {
        for j := 0; j < N; j++ {
            z01.PrintRune(rune('0' + sudoku[i][j]))
            z01.PrintRune(' ')
            if j == N-1 {
                z01.PrintRune('\n')
            }
        }
    }
}

func isSafetoPlace(sudoku [N][N]int, row int, col int, numberToPlace int) bool {
    // Check if it is safe to place on the same row
    for i := 0; i < N; i++ {
        if sudoku[row][i] == numberToPlace {
            return false
        }
    }

    // Check if it is safe to place on the same column
    for i := 0; i < N; i++ {
        if sudoku[i][col] == numberToPlace {
            return false
        }
    }

    // Check if it is safe to place in the same grid, in other words the 3x3 it is in.
    sameRow := row - row%3
    sameCol := col - col%3
    for i := 0; i < 3; i++ {
        for j := 0; j < 3; j++ {
            if sudoku[i+sameRow][j+sameCol] == numberToPlace {
                return false
            }
        }
    }

    return true
}

// function to find an empty location in the sudoku to be called by solveSudoku
func findEmptyLocation(sudoku [N][N]int) (int, int, bool) {
    for i := 0; i < N; i++ {
        for j := 0; j < N; j++ {
            if sudoku[i][j] == 0 {
                return i, j, true
            }
        }
    }
    return -1, -1, false
}

// Function to solve the Sudoku using backtracking
func solveSudoku(sudoku *[N][N]int) bool {
    // call find empty location to find the next empty location.
    row, col, isEmpty := findEmptyLocation(*sudoku)
    // ending the function loop, or "recursive condition"
    if !isEmpty {
        return true
    }

    for num := 1; num <= N; num++ {
        // if safe then place.
        if isSafetoPlace(*sudoku, row, col, num) {
            sudoku[row][col] = num
            if solveSudoku(sudoku) {
                return true
            }
            sudoku[row][col] = 0 // Backtrack if it doesn't return true ( which would end the function ).
        }
    }

    // return false if it isn't solved, since it's most likely unsolvable.
    return false
}