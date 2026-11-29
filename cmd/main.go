package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	var sum int64
	var index int64 = 0
	reader := os.Stdin
	writer := os.Stdout
	scanner := bufio.NewScanner(reader)

	for scanner.Scan() {
		strLine := scanner.Text()
		parsedInt, err := strconv.ParseInt(strLine, 0, 0)
		if err != nil {
			_, _ = writer.WriteString(fmt.Sprintf("Ligne %d : « %s » n'est pas un entier, ignorée \n", index, strLine))
			//fmt.Printf("Ligne %d : « %s » n'est pas un entier, ignorée \n", index, strLine)
			// On attend la prochaine entrée
			continue
		}
		sum += parsedInt
		index++

		// Signal de sortie ctrl+z
	}
	// on sort parce que erreur ou scanner.scan à false
	if scanner.Err() != nil {
		panic(scanner.Err())
		// On a une erreur mais qui n'est pas io.EOF
	}
	// On peut calculer la somme et la moyenne
	if index == 0 {
		fmt.Println("Aucune donnée")
	} else {
		fmt.Printf("Somme : %d\n", sum)
		fmt.Printf("Moyenne : %d\n", sum/index)
	}
}
