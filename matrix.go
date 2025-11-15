package main

import (
	"fmt"
)

func main() {
	fmt.Println("Что сделать?")
	fmt.Println("1 - Сложение матриц")
	fmt.Println("2 - Вычитание матриц")
	fmt.Println("3 - Умножение на число")
	fmt.Println("4 - Умножение матриц")

	var opt int
	fmt.Scan(&opt)

	switch opt {
	case 1:
		runOp(sum, "сложения")
	case 2:
		runOp(diff, "вычитания")
	case 3:
		scale()
	case 4:
		mul()
	default:
		fmt.Println("Неверный выбор")
	}
}

func getMatrix(label string) [][]float64 {
	var r, c int
	fmt.Printf("Введите размер матрицы %s: ", label)
	fmt.Scan(&r, &c)

	m := make([][]float64, r)
	fmt.Printf("Введите элементы матрицы %s:\n", label)

	for i := 0; i < r; i++ {
		row := make([]float64, c)
		for j := 0; j < c; j++ {
			fmt.Scan(&row[j])
		}
		m[i] = row
	}
	return m
}

func show(m [][]float64) {
	for _, row := range m {
		for _, v := range row {
			fmt.Printf("%.2f\t", v)
		}
		fmt.Println()
	}
}

func sum(a, b [][]float64) [][]float64 {
	return apply(a, b, func(x, y float64) float64 { return x + y })
}

func diff(a, b [][]float64) [][]float64 {
	return apply(a, b, func(x, y float64) float64 { return x - y })
}

func apply(a, b [][]float64, f func(float64, float64) float64) [][]float64 {
	r := len(a)
	c := len(a[0])
	out := make([][]float64, r)

	for i := 0; i < r; i++ {
		line := make([]float64, c)
		for j := 0; j < c; j++ {
			line[j] = f(a[i][j], b[i][j])
		}
		out[i] = line
	}
	return out
}

func scale() {
	m := getMatrix("")
	var k float64
	fmt.Print("Введите число: ")
	fmt.Scan(&k)

	res := make([][]float64, len(m))
	for i := 0; i < len(m); i++ {
		row := make([]float64, len(m[i]))
		for j := range m[i] {
			row[j] = m[i][j] * k
		}
		res[i] = row
	}

	fmt.Println("Результат:")
	show(res)
}

func mul() {
	a := getMatrix("A")
	b := getMatrix("B")

	if len(a[0]) != len(b) {
		fmt.Println("Ошибка: размеры не совпадают")
		return
	}

	res := make([][]float64, len(a))
	for i := 0; i < len(a); i++ {
		row := make([]float64, len(b[0]))
		for j := 0; j < len(b[0]); j++ {
			var sum float64
			for k := 0; k < len(b); k++ {
				sum += a[i][k] * b[k][j]
			}
			row[j] = sum
		}
		res[i] = row
	}

	fmt.Println("Результат:")
	show(res)
}

type op func([][]float64, [][]float64) [][]float64

func runOp(f op, name string) {
	fmt.Printf("Введите матрицы для %s\n", name)
	a := getMatrix("A")
	b := getMatrix("B")

	if len(a) != len(b) || len(a[0]) != len(b[0]) {
		fmt.Println("Ошибка: размерности должны совпадать")
		return
	}

	fmt.Println("Результат:")
	show(f(a, b))
}
