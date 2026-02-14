package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// 1. Definimos la estructura segun basada en la documentacion (response objects),los parametros dentro de los estructs son los parametros que vamos a utilizar segun los objetos
// de host tomamos los datos importantes host, port y status(estado pude ser READYERROR, esta nos confirma si se conecto la api )
type Host struct {
	Host      string     `json:"host"`
	Port      int        `json:"port"`
	Status    string     `json:"status"`
	Endpoints []Endpoint `json:"endpoints"` // Un Slice (Endopoint) en el struct para dentro del host acceder a los datos endpoint
}

// de endpoint tomamos los datos importantes ipAddress(direccion ip), grade(Posibles evaluaciones A+,A,B,T y F),  statusMessage (READY, solo es este si obtiene el endpoint)
type Endpoint struct {
	IPAddress     string `json:"ipAddress"`
	Grade         string `json:"grade"`
	Progress      int    `json:"progress"`
	StatusMessage string `json:"statusMessage"`
}

func main() {

	//3.en el main hacemos el ingreso del dominio y llamamos a la funcion de analisis
	var entry string
	fmt.Print("Ingresa el dominio (ej. google.com): ")
	fmt.Scanln(&entry)
	analyzeDomain(entry)
}

// 2. funcion de analisis del dominio (domain = dominio (entry))
func analyzeDomain(domain string) {
	// Accedemos a la API a la vez de que analizamos el dominio, haciendo uso de las Llamadas de protocolo (Protocol calls)
	// Nota: API CALL (analyze) , la implementamos con el parametros 'startNew=on' (Usamos resultados nuevos, no viejos del cache) , segun es uso del protocolo la invocamos con esta
	Url := fmt.Sprintf("https://api.ssllabs.com/api/v2/analyze?host=%s&startNew=on", domain)

	//para confirmar el url del dominio
	fmt.Println(Url)

	//4. hacemos el ciclo (un for indefinido),  hace el analisis constante hasta que se cumpla algun estado
	for {
		//Get accedemos a la url
		//nota: usamos dos valores, resp (respuesta) y err (error), declaramos las dos variables deiboa que no se nos permite usar solo una si unamos una condicion de error o vacio (asi que no todo se puede hacer con resp)
		resp, err := http.Get(Url)

		// primera condicion de error, si no hay conexion
		if err != nil {
			fmt.Printf("Error de red: %v\n", err)
			return
		}

		//.5 acceso al contenido del dominio, por medio de una variable que contiene el contenido del objeto (host)
		var data Host

		// obetemos los datos del dominio (JSON), usamos nunevamente el err para volver a usar una condicion de error
		err = json.NewDecoder(resp.Body).Decode(&data)
		resp.Body.Close() //lo cerramos

		// error si no se pudo leer el json
		if err != nil {
			fmt.Printf("Error al interpretar los datos: %v\n", err)
			return
		}

		// dominio y estado de analisis
		fmt.Printf("Analizando %s... Estado: %s\n", domain, data.Status)
		// Si hay al menos un endpoint, mostramos su progreso individual
		if len(data.Endpoints) > 0 {
			progresoActual := data.Endpoints[0].Progress
			if progresoActual >= 0 {
				fmt.Printf(" >>> Progreso del servidor: %d%%\n", progresoActual)
			}
		}

		// Cuando el estado sea READY, imprimimos los resultados (Funcion printResults)
		if data.Status == "READY" {
			fmt.Printf(">>> Puerto de entrada...%v\n", data.Port)
			printResults(data)
			break
			// Si el estado es ERROR, imprimimos el error
		} else if data.Status == "ERROR" {
			fmt.Println("La API devolvió un error en el análisis.")
			break
		}
		// 8. Si no es READY, hacemos un nuevo ciclo, y el ciclo se repite hasta que se cumpla algun estado
		Url = fmt.Sprintf("https://api.ssllabs.com/api/v2/analyze?host=%s", domain)
		time.Sleep(10 * time.Second) // Esperamos 10 segundos según la recomendación de la doc
	}
}

// 6. funcion para detectar, usar e imprimir resultados
func printResults(r Host) {

	fmt.Printf("\n--- Reporte Final para %s ---\n", r.Host)
	//Si no hay endpoints, imprimimos el error
	if len(r.Endpoints) == 0 {
		fmt.Println("No se encontraron endpoints.")
		return
	}

	//Resultados
	// 7. por medio de un ciclo que recorremos los endpoints (traido desde el host)
	for _, e := range r.Endpoints {
		fmt.Printf("Servidor IP: %s | Calificación TLS: %s\n", e.IPAddress, e.Grade)
	}

}
