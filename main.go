// package main

// import (
// 	"fmt"
// 	"log"
// 	"net/http"
// )

// func homeHandler(w http.ResponseWriter, r *http.Request) {
// 	if r.URL.Path != "/home" {
// 		http.Error(w, "404 NOT FOUND", http.StatusNotFound)
// 		return
// 	}
// 	if r.Method != "Get" {
// 		http.Error(w, "404 NOT FOUND", http.StatusNotFound)
// 		return
// 	}
// 	fmt.Fprintf(w, "HELLO")
// }

// func formHandler(w http.ResponseWriter, r *http.Request) {
// 	if err := r.ParseForm(); err != nil {
// 		fmt.Fprintf(w, "ParseFormError %v", err)
// 		return
// 	}
// 	fmt.Fprintf(w, "POST REQUEST SUCCESS")
// 	name := r.FormValue("name")
// 	age := r.FormValue("age")

// 	fmt.Fprintf(w, "NAME=%s\n", name)
// 	fmt.Fprintf(w, "AGE=%s\n", age)
// }

// func main() {
// 	fileServer := http.FileServer(http.Dir("./static"))
// 	http.Handle("/", fileServer)
// 	http.HandleFunc("/home", homeHandler)
// 	http.HandleFunc("/form", formHandler)

// 	fmt.Printf("Starting server at port 8080\n")
// 	if err := http.ListenAndServe(":8080", nil); err != nil {
// 		log.Fatal(err)
// 	}
// }

package main

import (
	"net/http"
	"fmt"
	"log"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/home" {
		http.Error(w, "404 NOT FOUND", http.StatusNotFound)
		return
	}
	if r.Method != "GET" {
		http.Error(w, "404 NIT FOUND", http.StatusNotFound)
		return
	}

	fmt.Fprintf(w, "HELLO")
}

func formHandler(w http.ResponseWriter, r *http.Request){
	if err := r.ParseForm(); err != nil {
		fmt.Fprintf(w, "PARSE FORM ERROR %v", err)
		return
	}
	name := r.FormValue("name")
	age := r.FormValue("age")

	fmt.Fprintf(w, "Name=%s\n", name)
	fmt.Fprintf(w, "Age=%s\n", age)
}

func main() {
	fileServer := http.FileServer(http.Dir("./static"))
	http.Handle("/", fileServer)
	http.HandleFunc("/home", homeHandler)
	http.HandleFunc("/form", formHandler)

	fmt.Printf("STARTING THE SERVER\n")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}