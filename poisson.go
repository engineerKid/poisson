package main

import (
	"encoding/csv"
	"io"
	"math"
	"os"
	"strconv"
)

func main() {
	Solver()
}

func Solver() {
	const (
		Nx     = 80
		Ny     = 80
		h      = 1. / Nx
		resTol = 1e-8
	)

	u := make([][]float64, Nx)
	for i := range u {
		u[i] = make([]float64, Ny)
	}

	res := 1.0

	for k := 0; k < 10000; k++ {

		for i := 1; i < Nx-1; i++ {
			for j := 1; j < Ny-1; j++ {
				x := float64(i) / Nx
				y := float64(j) / Ny

				u[i][j] = 0.25 * (u[i+1][j] +
					u[i-1][j] +
					u[i][j+1] +
					u[i][j-1] +
					h*h*f(x, y))
			}
		}

		if k%100 == 0 {
			res = 0.0
			for i := 1; i < Nx-1; i++ {
				for j := 1; j < Ny-1; j++ {
					x := float64(i) / Nx
					y := float64(j) / Ny

					r := h*h*f(x, y) -
						(4.0*u[i][j] -
							u[i-1][j] -
							u[i+1][j] -
							u[i][j+1] -
							u[i][j-1])

					res += r * r
				}
			}
			res = math.Sqrt(res)
			println(k, res)

			if res < resTol {
				break
			}
		}
	}

	file, _ := os.Create("u.csv")
	defer file.Close()
	WriteMatrix(file, u, Nx, Ny)
}

func WriteMatrix(out io.Writer, u [][]float64, Nx, Ny int) {
	writer := csv.NewWriter(out)
	s := make([]string, Ny)

	for i := 0; i < Nx; i++ {
		for j := 0; j < Ny; j++ {
			s[j] = strconv.FormatFloat(u[i][j], 'f', -1, 64)
		}
		writer.Write(s)
	}
	writer.Flush()
}

func f(x float64, y float64) float64 {
	return 8. * math.Pi * math.Pi *
		math.Sin(2.*math.Pi*x) *
		math.Sin(2.*math.Pi*y)
}
