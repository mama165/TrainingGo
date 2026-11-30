package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	var sum int64
	var integerCount int64
	var position int64
	reader := os.Stdin
	writer := os.Stdout
	errorWriter := os.Stderr
	scanner := bufio.NewScanner(reader)

	for scanner.Scan() {
		position++
		strLine := scanner.Text()
		parsedInt, err := strconv.ParseInt(strLine, 0, 64)
		if err != nil {
			_, _ = fmt.Fprintf(errorWriter, fmt.Sprintf("Ligne %d : « %s » n'est pas un entier, ignorée \n", position, strLine))
			continue
		}
		sum += parsedInt
		integerCount++
	}
	if err := scanner.Err(); err != nil {
		_, _ = fmt.Fprintf(errorWriter, "An error has occurred when reading from stdin: %v", err)
		os.Exit(1)
	}
	if integerCount == 0 {
		fmt.Fprint(writer, "Aucune donnée")
	} else {
		fmt.Fprintf(writer, "Somme : %d\n", sum)
		fmt.Fprintf(writer, "Moyenne : %.2f\n", float64(sum)/float64(integerCount))
	}
}
