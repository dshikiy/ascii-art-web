package main

import (
	ascii "ascii/app"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"
)

type ExecOutput struct {
	In  string
	Out string
}

func ValidAscii(s string) bool {
	for _, i := range []byte(s) {
		if i > 127 {
			return false
		}
	}
	return true
}

func internalServerError(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusInternalServerError)
	t, _ := template.ParseFiles("error/500.html")
	err := t.Execute(w, nil)
	if err != nil {
		log.Println("Error executing 500 template:", err)
	}
}

func Handler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		w.WriteHeader(http.StatusNotFound)
		t, err := template.ParseFiles("error/404.html")
		if err != nil {
			internalServerError(w, r)
			return
		}
		t.Execute(w, nil)
		return
	}

	switch r.Method {
	case "GET":
		t, err := template.ParseFiles("index.html")
		if err != nil {
			internalServerError(w, r)
			return
		}
		t.Execute(w, nil)

	case "POST":
		err := r.ParseForm()
		if err != nil {
			internalServerError(w, r)
			return
		}

		input := r.Form.Get("input")
		font := r.Form.Get("font")

		input = strings.ReplaceAll(input, "\\n", "\n")

		if !ValidAscii(input) {
			w.WriteHeader(http.StatusBadRequest)
			t, err := template.ParseFiles("error/400.html")
			if err != nil {
				internalServerError(w, r)
				return
			}
			t.Execute(w, nil)
			return
		}

		output, status := ascii.AsciiOutput(input, font)
		log.Printf("method: %v / font: %v / input: %q / statuscode: %v\n", r.Method, font, input, status)

		if status == 500 {
			internalServerError(w, r)
			return
		}

		ex := ExecOutput{
			In:  input,
			Out: output,
		}

		t, err := template.ParseFiles("index.html")
		if err != nil {
			internalServerError(w, r)
			return
		}
		t.Execute(w, ex)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {
	log.Println("Server is starting on port 8080...")
	http.HandleFunc("/", Handler)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	fmt.Println("Server up at port 8080\nHTTP status:", http.StatusOK)
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
