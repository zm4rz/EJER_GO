package main

import "fmt"

func main(){
	fmt.Println("Bienvenido a la aplicacion de sexto compu")
	nombre, err:= leerTexto("ingrese su nombre:");
	if err != nil{
		fmt.Println("error al ller el nombre", err);
		return
	}
	edad, err:= leerTexto("ingrese su edad:");
	if err != nil{
		fmt.Println("error al leer edad", err);
		return
	}
	fmt.Printf("HOLA %s, tienes %s años de edad \n", nombre, edad);
}

