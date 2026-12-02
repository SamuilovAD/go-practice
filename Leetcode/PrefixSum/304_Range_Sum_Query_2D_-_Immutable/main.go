package main

import "fmt"

func main() {
	matrix := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}

	nm := Constructor(matrix)

	fmt.Println(nm.SumRegion(1, 1, 2, 2)) // 28: 5 + 6 + 8 + 9
	fmt.Println(nm.SumRegion(0, 0, 2, 2)) // 45: entire matrix
	fmt.Println(nm.SumRegion(1, 1, 1, 1)) // 5: center cell
}

type NumMatrix struct {
	ps [][]int
}

// Constructor takes O(rows * cols) time and space.
func Constructor(matrix [][]int) NumMatrix {
	if len(matrix) == 0 {
		return NumMatrix{}
	}

	rows, cols := len(matrix), len(matrix[0])
	ps := make([][]int, rows+1)
	for r := range ps {
		ps[r] = make([]int, cols+1)
	}

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			ps[r+1][c+1] = ps[r][c+1] + ps[r+1][c] - ps[r][c] + matrix[r][c]
		}
	}

	return NumMatrix{ps: ps}
}

// SumRegion takes O(1) time and extra space.
func (nm *NumMatrix) SumRegion(row1, col1, row2, col2 int) int {
	return nm.ps[row2+1][col2+1] -
		nm.ps[row1][col2+1] -
		nm.ps[row2+1][col1] +
		nm.ps[row1][col1]
}
