package gauss_seidel

import (
	"errors"
	"math"
)

func GaussSeidel(A [][]float64, B []float64, tol float64, maxIter int) ([]float64, error) {
	n := len(A)
	if n == 0 || len(B) != n {
		return nil, errors.New("invalid system size")
	}

	for i := 0; i < n; i++ {
		if len(A[i]) != n || A[i][i] == 0 {
			return nil, errors.New("invalid matrix")
		}
	}

	x := make([]float64, n)
	xPrev := make([]float64, n)

	for iter := 0; iter < maxIter; iter++ {
		copy(xPrev, x)
		for i := 0; i < n; i++ {
			sum := 0.0
			for j := 0; j < n; j++ {
				if j != i {
					sum += A[i][j] * x[j]
				}
			}
			x[i] = (B[i] - sum) / A[i][i]
		}

		converged := true
		for i := 0; i < n; i++ {
			if math.Abs(x[i]-xPrev[i]) > tol {
				converged = false
				break
			}
		}
		if converged {
			return x, nil
		}
	}

	return x, errors.New("method did not converge")
}
