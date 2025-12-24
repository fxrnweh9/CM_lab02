package relaxation

import (
	"errors"
	"math"
)

func Relaxation(A [][]float64, B []float64, eps float64, maxIter int) ([]float64, error) {
	n := len(A)
	if n == 0 || len(B) != n {
		return nil, errors.New("invalid system size")
	}

	for i := 0; i < n; i++ {
		if len(A[i]) != n {
			return nil, errors.New("matrix must be square")
		}
	}

	for i := 0; i < n; i++ {
		sum := 0.0
		for j := 0; j < n; j++ {
			if i != j {
				sum += math.Abs(A[i][j])
			}
		}
		if math.Abs(A[i][i]) <= sum {
			return nil, errors.New("matrix is not diagonally dominant; method may not converge")
		}
	}

	x := make([]float64, n)
	omega := 1.0
	for iter := 0; iter < maxIter; iter++ {
		maxDiff := 0.0
		for i := 0; i < n; i++ {
			sum := 0.0
			for j := 0; j < n; j++ {
				if j != i {
					sum += A[i][j] * x[j]
				}
			}
			newXi := (1-omega)*x[i] + omega*(B[i]-sum)/A[i][i]
			diff := math.Abs(newXi - x[i])
			if diff > maxDiff {
				maxDiff = diff
			}
			x[i] = newXi
		}
		if maxDiff < eps {
			return x, nil
		}
	}

	return nil, errors.New("method did not converge within max iterations")
}
