package main 


import "fmt"
     

// Estructura Libro con Titulo, Autor y Año
type Libro struct {
Titulo string
Autor string
Año int
}

func main() {
// Creamos un slice para guardar 10 libros
var libros [10]Libro

// Ingresamos 10 datos
libros[0] = Libro{"Cien años de soledad", "Gabriel García Márquez", 1967}
libros[1] = Libro{"El principito", "Antoine de Saint-Exupéry", 1943}
libros[2] = Libro{"1984", "George Orwell", 1949}
libros[3] = Libro{"El Hobbit", "J.R.R. Tolkien", 1937}
libros[4] = Libro{"Ready Player One", "Ernest Cline", 2011}
libros[5] = Libro{"The Martian", "Andy Weir", 2014} // Entra en el reto
libros[6] = Libro{"All the Light We Cannot See", "Anthony Doerr", 2014} // Entra en el reto
libros[7] = Libro{"Goosebumps", "R.L. Stine", 2015} // Entra en el reto
libros[8] = Libro{"Harry Potter", "J.K. Rowling", 1997}
libros[9] = Libro{"Dune", "Frank Herbert", 1965}

// 1. Mostrar todos los datos
fmt.Println("=== TODOS LOS LIBROS ===")
for i, libro := range libros {
fmt.Printf("%d. Título: %s | Autor: %s | Año: %d\n", i+1, libro.Titulo, libro.Autor, libro.Año)
}

// 2. Reto: Mostrar libros entre 2014 y 2015
fmt.Println("\n=== LIBROS DE 2014 A 2015 ===")
encontrados := false
for _, libro := range libros {
if libro.Año >= 2014 && libro.Año <= 2015 {
fmt.Printf("Título: %s | Autor: %s | Año: %d\n", libro.Titulo, libro.Autor, libro.Año)
encontrados = true
}
}

if!encontrados {
fmt.Println("No hay libros entre 2014 y 2015")
}
}