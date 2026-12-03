package main

import (
	"fmt"
	"net/http"
)

func inicio(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hola, mundo desde Go!")
}

func despedida(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Cierre de sesión exitoso. ¡Hasta pronto!")
}

func main() {
	http.HandleFunc("/", inicio)
	http.HandleFunc("/bye", despedida)

	fmt.Println("Servidor escuchando en el puerto 8080...")
	http.ListenAndServe(":8080", nil)
}
