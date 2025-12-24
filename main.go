package main

import (
	"errors"
	"fmt"
)

func Determinant(matrix [][]float64) (float64, error) {

	if len(matrix) != 2 {
		return 0.0, errors.New("System is either singular or not compatible")
	}

	if len(matrix[0]) != 2 {
		return 0.0, errors.New("System is either singular or not compatible")
	}

	if len(matrix[1]) != 2 {
		return 0.0, errors.New("System is either singular or not compatible")
	}

	a := matrix[0][0]
	b := matrix[0][1]
	c := matrix[1][0]
	d := matrix[1][1]

	return (a * d) - (b * c), nil
}

func CramerWithFor(A [][]float64, B []float64) ([]float64, error) {

	n := len(A)

	if n != 2 || len(B) != n {
		return nil, errors.New("System is either singular or not compatible")
	}

	D, err := Determinant(A)
	if err != nil {
		return nil, err
	}
	if D == 0 {
		return nil, errors.New("System is either singular or not compatible")
	}

	x := make([]float64, n)

	for k := 0; k < n; k++ {
		// create copy matrix A
		Dk := make([][]float64, n)
		for i := 0; i < n; i++ {
			Dk[i] = make([]float64, n)
			copy(Dk[i], A[i])
		}

		// change column B
		for m := 0; m < n; m++ {
			Dk[m][k] = B[m]
		}

		Di, err := Determinant(Dk)
		if err != nil {
			return nil, err
		}

		x[k] = Di / D
	}

	return x, nil
}

func Cramer(A [][]float64, B []float64) ([]float64, error) {

	if len(A) != 2 || len(A[1]) != 2 || len(A[0]) != 2 || len(B) != 2 {
		return nil, errors.New("System is either singular or not compatible")
	}

	D, err := Determinant(A)

	if err != nil {
		return nil, err
	}

	if D == 0 {
		return nil, errors.New("System is either singular or not compatible")
	}

	A1 := [][]float64{
		{0, 0},
		{0, 0},
	}

	A2 := [][]float64{
		{0, 0},
		{0, 0},
	}

	A1[0][0] = A[0][0]
	A1[0][1] = A[0][1]
	A1[1][0] = A[1][0]
	A1[1][1] = A[1][1]

	A1[0][0] = B[0]
	A1[1][0] = B[1]

	A2[0][0] = A[0][0]
	A2[0][1] = A[0][1]
	A2[1][0] = A[1][0]
	A2[1][1] = A[1][1]

	A2[0][1] = B[0]
	A2[1][1] = B[1]

	D1, err := Determinant(A1)
	if err != nil {
		return nil, err
	}
	D2, err := Determinant(A2)
	if err != nil {
		return nil, err
	}

	x1 := D1 / D
	x2 := D2 / D

	return []float64{x1, x2}, nil
}

func main() {

	A := [][]float64{
		{2, 3},
		{4, 1},
	}

	B := []float64{5, 11}

	result, err := Cramer(A, B)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	result2, err2 := CramerWithFor(A, B)

	if err2 != nil {
		fmt.Println("Error:", err2)
	}

	fmt.Println(result, result2)
	fmt.Println(result, err)

}
