package main 

import (
	"errors"
	"fmt"
);
 //listas enlazadas simples
type Listas struct{
	Cabeza *Nodo //puntero al primer nodo
	
}
//insertar inicio 
func(Lis *Listas) InsertarInicio(valor int){
	nuevo := &	Nodo(Valor: valor)
	nuevo.Siguiente = Lis.Cabeza
	Lis.Cabeza = nuevo;
}
//insertar final
func(Lis *Listas) InsertarFinal(valor int){
	nuevo := &	Nodo(Valor: valor)
	if Lis.Cabeza == nil{
	   Lis.Cabeza = nuevo;
	   return 
	}
	actualizar := Lis.Cabeza
	for actualizar.Siguiente !=nil{
		actualizar = actualizar.Siguiente
	}
	actualizar.Siguiente = nuevo;
}
//imprimir Lista
func(Lis *Listas) imprimir(){
	ListaCompleta := Lis.Cabeza
	for ListaCompleta != nil{
		fmt.Printf("%d = ", ListaCompleta.Valor);
		ListaCompleta = ListaCompleta.Siguiente
	}
	fmt.Println("null");
}
//Buscar, verificar, analizar si valor existe en la lista
func(Lis *Listas) Buscar(valor int) bool{
	ListaCompleta := Lis.Cabeza;
	for ListaCompleta != nil{
		ListaCompleta = ListaCompleta.Siguiente
	}
}
 