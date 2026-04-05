package cmd

import (
	"fmt"
	"log"
	"os"
)

func SetKeyValue (filename,setkey, setvalue string) error{
	file, err := os.Open(filename)
	if err != nil{
		log.Print(err)
		return err
	}

	defer file.Close()
	newMap := map[string]string{setkey:setvalue}
	for k,v := range newMap{
		fmt.Fprintf(file,"%s: %d\n",k,v)
	}
	return nil
}
