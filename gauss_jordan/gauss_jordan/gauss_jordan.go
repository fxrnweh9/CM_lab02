package gauss

import "errors"

func GaussJordan(A [][]float64, b []float64) ([]float64, error) {
	n := len(A)

	if n == 0 || len(b) != n {
		return nil, errors.New("invalid system size")
	}

	for i := 0; i < n; i++ {
		if len(A[i]) != n {
			return nil, errors.New("matrix must be square")
		}
	}

	// Gauss–Jordan elimination
	for k := 0; k < n; k++ {

		// Partial pivoting
		maxRow := k
		for i := k + 1; i < n; i++ {
			if abs(A[i][k]) > abs(A[maxRow][k]) {
				maxRow = i
			}
		}

		if A[maxRow][k] == 0 {
			return nil, errors.New("singular matrix")
		}

		// Swap rows
		A[k], A[maxRow] = A[maxRow], A[k]
		b[k], b[maxRow] = b[maxRow], b[k]

		// Normalize pivot row
		pivot := A[k][k]
		for j := 0; j < n; j++ {
			A[k][j] /= pivot
		}
		b[k] /= pivot

		// Eliminate column k in other rows
		for i := 0; i < n; i++ {
			if i == k {
				continue
			}
			factor := A[i][k]
			for j := 0; j < n; j++ {
				A[i][j] -= factor * A[k][j]
			}
			b[i] -= factor * b[k]
		}
	}

	return b, nil
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
