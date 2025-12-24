package jacobi

import "errors"

func Jacobi(
	A [][]float64,
	b []float64,
	eps float64,
	maxIter int) ([]float64, error) {

	n := len(A)
	if n == 0 || len(b) != n {
		return nil, errors.New("invalid system size")
	}

	for i := 0; i < n; i++ {
		if len(A[i]) != n || A[i][i] == 0 {
			return nil, errors.New("invalid matrix")
		}
	}

	x := make([]float64, n)    // x(k)
	xNew := make([]float64, n) // x(k+1)

	for iter := 0; iter < maxIter; iter++ {

		// Step: compute c[i]
		for i := 0; i < n; i++ {
			sum := b[i]
			for j := 0; j < n; j++ {
				if i != j {
					sum -= A[i][j] * x[j]
				}
			}
			xNew[i] = sum / A[i][i]
		}

		// convergence check
		converged := true
		for i := 0; i < n; i++ {
			if abs(xNew[i]-x[i]) > eps {
				converged = false
				break
			}
		}

		// copy xNew → x
		for i := 0; i < n; i++ {
			x[i] = xNew[i]
		}

		if converged {
			return x, nil
		}
	}

	return x, errors.New("method did not converge")
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
