package main

import "fmt"

// PrintSlice выводит элементы любого слайса.
// T - параметр типа, [T any] означает "любой тип".
func PrintSlice[T any](s []T) {
    for _, v := range s {
        fmt.Print(v, " ")
    }
    fmt.Println()
}

func main() {
    PrintSlice([]int{1, 2, 3})       // Работает с int
    PrintSlice([]string{"a", "b"})   // Работает с string
}