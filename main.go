package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Enter a list of numbers separated by space")
	scanner := bufio.NewScanner((os.Stdin))
	scanner.Scan()
	txt := scanner.Text()
	fields := strings.Fields(txt)
	numbers := []int{}
	for _, f := range fields {
		number, err := strconv.Atoi(f)
		if err != nil {
			fmt.Println("Invalid input")
		}
		numbers = append(numbers, number)
	}
	max, min := numbers[0], numbers[0]
	sum := 0
	mid := len(numbers) / 2
	evens := []int{}
	for _, n := range numbers {
		if n > max {
			max = n
		}
		if n < min {
			min = n
		}
		sum += n
		if n%2 == 0 {
			evens = append(evens, n)
		}
	}
	var median float64
	if len(numbers)%2 == 0 {
		median = float64(numbers[mid-1]+numbers[mid]) / 2
	} else {
		median = float64(numbers[mid])
	}
	fmt.Printf("Evens:%v\n", evens)
	fmt.Printf("Sum:%d\n", sum)
	fmt.Printf("Average:%.2f\n", float64(sum)/float64(len(numbers)))
	fmt.Printf("Maximum:%d\n", max)
	fmt.Printf("Minmum:%d\n", min)
	fmt.Printf("Median:%.2f\n", median)

}
