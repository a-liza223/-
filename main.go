package main

import "fmt"

func main() {
	var choice int

	for {
		fmt.Println("--- Калькулятор матриц ---")
		fmt.Println("1. Сложить 2 матрицы")
		fmt.Println("2. Умножить матрицу на число")
		fmt.Println("3. Умножить матрицы")
		fmt.Println("4. Выйти")
		fmt.Print("Выберите действие (1-4): ")
		fmt.Scan(&choice)

		if choice == 4 {
			fmt.Println("Выход.")
			break
		}

		if choice < 1 || choice > 3 {
			fmt.Println("Неверный выбор. Попробуйте снова.")
			fmt.Println()
			continue
		}

		var size int
		fmt.Print("Выберите размерность (2 или 3): ")
		fmt.Scan(&size)

		if size != 2 && size != 3 {
			fmt.Println("Поддерживаются только размеры 2 и 3.")
			fmt.Println()
			continue
		}

		switch choice {
		case 1: // Сложение
			if size == 2 {
				var A, B, C [2][2]int
				fmt.Println("Введите первую матрицу:")
				for i := 0; i < 2; i++ {
					for j := 0; j < 2; j++ {
						fmt.Scan(&A[i][j])
					}
				}
				fmt.Println("Введите вторую матрицу:")
				for i := 0; i < 2; i++ {
					for j := 0; j < 2; j++ {
						fmt.Scan(&B[i][j])
					}
				}
				for i := 0; i < 2; i++ {
					for j := 0; j < 2; j++ {
						C[i][j] = A[i][j] + B[i][j]
					}
				}
				fmt.Println("Результат:")
				for i := 0; i < 2; i++ {
					for j := 0; j < 2; j++ {
						fmt.Print(C[i][j], " ")
					}
					fmt.Println()
				}
			} else { // size == 3
				var A, B, C [3][3]int
				fmt.Println("Введите первую матрицу:")
				for i := 0; i < 3; i++ {
					for j := 0; j < 3; j++ {
						fmt.Scan(&A[i][j])
					}
				}
				fmt.Println("Введите вторую матрицу:")
				for i := 0; i < 3; i++ {
					for j := 0; j < 3; j++ {
						fmt.Scan(&B[i][j])
					}
				}
				for i := 0; i < 3; i++ {
					for j := 0; j < 3; j++ {
						C[i][j] = A[i][j] + B[i][j]
					}
				}
				fmt.Println("Результат:")
				for i := 0; i < 3; i++ {
					for j := 0; j < 3; j++ {
						fmt.Print(C[i][j], " ")
					}
					fmt.Println()
				}
			}

		case 2: // Умножение на число
			var scalar int
			if size == 2 {
				var matrix [2][2]int
				fmt.Println("Введите матрицу:")
				for i := 0; i < 2; i++ {
					for j := 0; j < 2; j++ {
						fmt.Scan(&matrix[i][j])
					}
				}
				fmt.Print("Введите число, на которое нужно умножить: ")
				fmt.Scan(&scalar)
				for i := 0; i < 2; i++ {
					for j := 0; j < 2; j++ {
						matrix[i][j] *= scalar
					}
				}
				fmt.Println("Результат:")
				for i := 0; i < 2; i++ {
					for j := 0; j < 2; j++ {
						fmt.Print(matrix[i][j], " ")
					}
					fmt.Println()
				}
			} else { // size == 3
				var matrix [3][3]int
				fmt.Println("Введите матрицу:")
				for i := 0; i < 3; i++ {
					for j := 0; j < 3; j++ {
						fmt.Scan(&matrix[i][j])
					}
				}
				fmt.Print("Введите число (скаляр): ")
				fmt.Scan(&scalar)
				for i := 0; i < 3; i++ {
					for j := 0; j < 3; j++ {
						matrix[i][j] *= scalar
					}
				}
				fmt.Println("Результат:")
				for i := 0; i < 3; i++ {
					for j := 0; j < 3; j++ {
						fmt.Print(matrix[i][j], " ")
					}
					fmt.Println()
				}
			}

		case 3: // Умножение матриц
			if size == 2 {
				var A, B, C [2][2]int
				fmt.Println("Введите первую матрицу:")
				for i := 0; i < 2; i++ {
					for j := 0; j < 2; j++ {
						fmt.Scan(&A[i][j])
					}
				}
				fmt.Println("Введите вторую матрицу:")
				for i := 0; i < 2; i++ {
					for j := 0; j < 2; j++ {
						fmt.Scan(&B[i][j])
					}
				}
				// C = A * B
				for i := 0; i < 2; i++ {
					for j := 0; j < 2; j++ {
						C[i][j] = A[i][0]*B[0][j] + A[i][1]*B[1][j]
					}
				}
				fmt.Println("Результат:")
				for i := 0; i < 2; i++ {
					for j := 0; j < 2; j++ {
						fmt.Print(C[i][j], " ")
					}
					fmt.Println()
				}
			} else { // size == 3
				var A, B, C [3][3]int
				fmt.Println("Введите первую матрицу:")
				for i := 0; i < 3; i++ {
					for j := 0; j < 3; j++ {
						fmt.Scan(&A[i][j])
					}
				}
				fmt.Println("Введите вторую матрицу:")
				for i := 0; i < 3; i++ {
					for j := 0; j < 3; j++ {
						fmt.Scan(&B[i][j])
					}
				}
				// C = A * B
				for i := 0; i < 3; i++ {
					for j := 0; j < 3; j++ {
						C[i][j] = 0
						for k := 0; k < 3; k++ {
							C[i][j] += A[i][k] * B[k][j]
						}
					}
				}
				fmt.Println("Результат:")
				for i := 0; i < 3; i++ {
					for j := 0; j < 3; j++ {
						fmt.Print(C[i][j], " ")
					}
					fmt.Println()
				}
			}
		}

		fmt.Println() // пустая строка между итерациями
	}
}
