package main

import (
	"CM_lab02/gauss_seidel/gauss_seidel"
	"fmt"
)

func main() {
	A := [][]float64{
		{20, 1, -2},
		{3, 20, -1},
		{2, -3, 20},
	}

	B := []float64{17, -18, 25}

	tol := 0.001
	maxIter := 100

	x, err := gauss_seidel.GaussSeidel(A, B, tol, maxIter)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println(x)
}
