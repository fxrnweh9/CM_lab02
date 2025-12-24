package main

import (
	"CM_lab02/relaxation/relaxation"
	"fmt"
)

func main() {
	A := [][]float64{
		{4, 1, 1},
		{2, 7, 1},
		{1, -3, 12},
	}
	B := []float64{7, 18, 23}
	eps := 1e-6
	maxIter := 1000

	x, err := relaxation.Relaxation(A, B, eps, maxIter)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(x)
}
