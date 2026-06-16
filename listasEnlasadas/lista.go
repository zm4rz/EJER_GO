package main

import (
	"errors"
	"fmt"
)

// listas enlanzadas simples
type Listas struct {
	Cabeza *Nodo //puntero al primer nodo
}

//insertar inicio
func(Lis *Listas) InsertarInicio(valor int){
	nuevo := &Nodo{Valor: valor}
	nuevo.Siguiente = Lis.Cabeza
	Lis.Cabeza = nuevo;
};

//insertar finalS
func(Lis *Listas) InsertarFinal(valor int){
	nuevo := &Nodo{Valor: valor}
	if Lis.Cabeza == nil{
		Lis.Cabeza = nuevo;
		return
	}
	actualizar := Lis.Cabeza
	for actualizar.Siguiente != nil{
		actualizar = actualizar.Siguiente
	}
	actualizar.Siguiente = nuevo;
}

//imprimir lista
func(Lis *Listas) Imprimir(){
	ListaCompleta := Lis.Cabeza
	for ListaCompleta != nil{
		fmt.Printf("%d = ", ListaCompleta.Valor);
		ListaCompleta = ListaCompleta.Siguiente
	}

	fmt.Println("null");
}

//BUSCAR, VERIFICAR, ANALIZAR SI VALOR EXISTE EN LA LISTA
func(Lis *Listas) Buscar(valor int) bool{
	ListaCompleta := Lis.Cabeza; 
	for ListaCompleta != nil{
		if ListaCompleta.Valor == valor{
			return true;
		}
		ListaCompleta =  ListaCompleta.Siguiente;
	}
	return false;
}

func (Lis *Listas) Eliminar(valor int){
	if Lis.Cabeza == nil{//no puede haber cenizas sino fuego
		return;
	}
	if Lis.Cabeza.Valor == valor{
		Lis.Cabeza = Lis.Cabeza.Siguiente;
		return;
	}
	actual := Lis.Cabeza;
	for actual.Siguiente != nil && actual.Siguiente.Valor != valor{
		actual = actual.Siguiente
		return;
	}

	if actual.Siguiente != nil{
		actual.Siguiente = actual.Siguiente.Siguiente;
	}
}

//encontrar la longitud de la lista
func (Lis *Listas) Longitud() int{
	contador := 0
	actual := Lis.Cabeza;
	for actual != nil{
		contador++
		actual = actual.Siguiente
	}
	return contador;
}

//funcion 2 encontrar el ultimo dato
func (Lis *Listas) Ultimo() (int, error){
	if Lis.Cabeza == nil{
		return 0, 
		errors.New("Lista Vacia");
	}
	actual:= Lis.Cabeza
	for actual.Siguiente != nil{
		actual = actual.Siguiente
	}
	return actual.Valor, nil
}

// InsertarDespues coloca un nuevo nodo después del primero que tenga buscado
func (Lis *Listas) InsertarDespues(buscado, nuevo int) {
    actual := Lis.Cabeza
    for actual != nil {
        if actual.Valor == buscado {
            nuevoNodo := &Nodo{Valor: nuevo}
            nuevoNodo.Siguiente = actual.Siguiente
            actual.Siguiente = nuevoNodo
            return
        }
        actual = actual.Siguiente
    }
}

// Invertir da vuelta la lista (método clásico con tres punteros)
func (Lis *Listas) Invertir() {
    var prev, siguiente *Nodo
    actual := Lis.Cabeza
    for actual != nil {
        siguiente = actual.Siguiente
        actual.Siguiente = prev
        prev = actual
        actual = siguiente
    }
    Lis.Cabeza = prev
}

// EliminarDuplicados elimina valores repetidos (solo deja primera ocurrencia)
func (Lis *Listas) EliminarDuplicados() {
    if Lis.Cabeza == nil {
        return
    }
    vistos := make(map[int]bool)
    vistos[Lis.Cabeza.Valor] = true
    actual := Lis.Cabeza
    for actual.Siguiente != nil {
        if vistos[actual.Siguiente.Valor] {
            actual.Siguiente = actual.Siguiente.Siguiente
        } else {
            vistos[actual.Siguiente.Valor] = true
            actual = actual.Siguiente
        }
    }
}