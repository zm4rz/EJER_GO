package main 

import "fmt"

//contruir un estructura 

type Persona struct{
	Nombre string 
	Edad int 
}

func main(){
	p1 := Persona{"ana", 30}
	p2 := Persona{Nombre: "Luis", Edad: 18}
	
	fmt.Println(p1.Nombre,p1.Edad)
	fmt.Println(p2)

	p1.Edad = 40
	fmt.Println(p1)

	per:=[]Persona{
		{"jose", 18},
		{"Victor", 19},
		{"Chiquin", 20},
	}


	//creacion 2

	per2 := append(per, Persona{"Yun", 21})

	//correr el slice 
	for _, dato := range per2{
		fmt.Printf("DATO PERSONA, NOMBRE:  %s, EDAD: %d\n",
	    dato.Nombre,dato.Edad)
	}
}	