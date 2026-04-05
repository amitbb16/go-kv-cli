package cmd

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func GetValueByKey(filename, targetkey string) (string, error){
	file, err := os.Open(filename)

	if err != nil {
		log.Print(err)
		return "", nil
	}
	
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan(){
		line := scanner.Text()

		if line != "" {
			parts := strings.Split(line, ":")

			if len(parts) == 2 && strings.TrimSpace(parts[0]) == targetkey{
				return  strings.TrimSpace(parts[1]), nil
				
			}
		}
	}

	if err:= scanner.Err(); err != nil {
		return "", err

	}

	return "", fmt.Errorf("Key not found")

}
