package main

import "fmt"

func main(){

    pila := PilaNueva();

    fmt.Print("CREACION DE UNA PILA");
    pila.Imprimir();

    fmt.Print("AGREGAR DATOS (PUSH)");
    pila.push(12);
    pila.push(10);
    pila.push(0);
    pila.push(33);
    pila.push(10);
    pila.push(35);
    pila.push(14);
    pila.push(17);
    pila.push(3);
    pila.push(12);
    pila.push(10);
    pila.push(5);

    pila.Imprimir();

    // Punto 2: Invertir la pila
 pilaInvertida := invertirPila(pila)
 fmt.Print("Pila invertida: ")
 pilaInvertida.Mostrar()
 pila.Imprimir();

 // Punto 3: Tamaño
 fmt.Println("Tamaño de la pila:", pila.Tamano())
 pila.Imprimir();
}