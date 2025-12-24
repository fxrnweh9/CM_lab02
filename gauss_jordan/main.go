package main

import (
	gauss "CM_lab02/gauss_jordan/gauss_jordan"
	"fmt"
)

func main() {
	A := [][]float64{
		{1, 1, 1},
		{2, -3, 4},
		{3, 4, 5},
	}

	b := []float64{9, 13, 40}

	x, err := gauss.GaussJordan(A, b)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Solution:", x)
}
