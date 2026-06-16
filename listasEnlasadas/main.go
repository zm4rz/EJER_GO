package main 

import "fmt"

func main(){
	lista := Listas{}

	/*lista.InsertarFinal(10)
	lista.InsertarFinal(20)
	lista.InsertarFinal(5)
	lista.InsertarInicio(50)
	lista.Imprimir()

	fmt.Println("BUSCAR EL DATO 100",lista.Buscar(100))
	lista.Eliminar(5)
	lista.Imprimir()*/
	lista.InsertarFinal(15)
	lista.InsertarFinal(20)
	lista.InsertarFinal(10)
	lista.InsertarFinal(25)
	lista.Imprimir()

	fmt.Println("Buscar dato final ",lista.Buscar(25))
	lista.InsertarDespues(10, 20)
	lista.Imprimir()




}