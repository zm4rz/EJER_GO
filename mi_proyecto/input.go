package main

import (
    "fmt"
    "bufio"
    "os"
    "strings"
)

var reader = bufio.NewReader(os.Stdin)

func leerTexto(promt string)(string, error){
	fmt.Print(promt)//mostrar el mensaje mando de main
	texto, err := reader.ReadString('\n')
	if err != nil{
		return "", err
	}
	return strings.TrimpSpace(texto), nil
}