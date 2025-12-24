package main

import (
	"CM_lab02/jacobi/jacobi"
	"fmt"
)

func main() {
	A := [][]float64{
		{2, 1, 1},
		{1, 3, -1},
		{-1, 1, 2},
	}

	b := []float64{6, 0, 3}

	eps := 1e-6
	maxIter := 100

	x, err := jacobi.Jacobi(A, b, eps, maxIter)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Solution:")
	for i := range x {
		fmt.Printf("x%d = %.6f\n", i+1, x[i])
	}
}
