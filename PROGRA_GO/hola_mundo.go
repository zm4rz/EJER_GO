package main

import(
    "fmt"
    "bufio"
    "os"
    "strings"
)

func main(){
    reader := bufio.NewReader(os.Stdin)
    fmt.Print("Ingrese numero: ")
    nombre, _ := reader.ReadString('\n')
    nombre = strings.TrimSpace(nombre)

    fmt.Print("edad: ")
    edad, err := reader.ReadString("\n");
    if err != nil {
        fmt.Println("error al leer la edad:", err)
        return
    }
    edad = strings.TrimSpace(edad);
    fmt.Println("Edad:", edad);

}