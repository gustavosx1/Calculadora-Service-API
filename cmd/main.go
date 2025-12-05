package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
)

type Application struct {
	Logger *slog.Logger
}

func main() {
	Logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))

	app := &Application{
		Logger: Logger,
	}

	http.HandleFunc("/mult", app.multiHandler)
	http.HandleFunc("/sub", app.subHandler)
	http.HandleFunc("/div", app.divideHandler)
	http.HandleFunc("/soma", app.somaHandler)
	err := http.ListenAndServe(":6969", nil)
	fmt.Println("Server is running on port 6969")
	if err != nil {
		http.Error(nil, err.Error(), http.StatusInternalServerError)
	}
}

func (app *Application) subHandler(w http.ResponseWriter, r *http.Request) {
	app.Logger.Info("Request de Subtração recebida", slog.String("metodo", r.Method), slog.String("caminho", r.URL.Path))
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
	numStr1 := r.Header.Get("Number1")
	num1, err := strconv.Atoi(numStr1)
	if err != nil {
		fmt.Fprint(w, "Erro: Número inválido (Digite apenas números inteiros)")
		return
	}
	numStr2 := r.Header.Get("Number2")
	num2, err := strconv.Atoi(numStr2)
	if err != nil {
		fmt.Fprint(w, "Erro: Número inválido (Digite apenas números inteiros)")
		return
	}
	result := num1 - num2
	w.WriteHeader(http.StatusOK)
	_, err = fmt.Fprintf(w, "═══════════════════════════════════════\n        Resultado de %v - %v = %v\n═══════════════════════════════════════\n", num1, num2, result)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
}

func (app *Application) somaHandler(w http.ResponseWriter, r *http.Request) {
	app.Logger.Info("Request de Soma recebida", slog.String("metodo", r.Method), slog.String("caminho", r.URL.Path))
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}

	numStr1 := r.Header.Get("Number1")
	num1, err := strconv.Atoi(numStr1)
	if err != nil {
		fmt.Fprint(w, "Erro: Número inválido (Digite apenas números inteiros)")
		return
	}
	numStr2 := r.Header.Get("Number2")
	num2, err := strconv.Atoi(numStr2)
	if err != nil {
		fmt.Fprint(w, "Erro: Número inválido (Digite apenas números inteiros)")
		return
	}
	result := num1 + num2
	w.WriteHeader(http.StatusOK)
	_, err = fmt.Fprintf(w, "═══════════════════════════════════════\n        Resultado de %v + %v = %v\n═══════════════════════════════════════\n", num1, num2, result)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
}

func (app *Application) multiHandler(w http.ResponseWriter, r *http.Request) {
	app.Logger.Info("Request de Multiplicação recebida", slog.String("metodo", r.Method), slog.String("caminho", r.URL.Path))
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}

	numStr1 := r.Header.Get("Number1")
	num1, err := strconv.Atoi(numStr1)
	if err != nil {
		fmt.Fprint(w, "Erro: Número inválido (Digite apenas números inteiros)")
		return
	}
	numStr2 := r.Header.Get("Number2")
	num2, err := strconv.Atoi(numStr2)
	if err != nil {
		fmt.Fprint(w, "Erro: Número inválido (Digite apenas números inteiros)")
		return
	}
	result := num1 * num2
	w.WriteHeader(http.StatusOK)
	_, err = fmt.Fprintf(w, "═══════════════════════════════════════\n        Resultado de %v X %v = %v\n═══════════════════════════════════════\n", num1, num2, result)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
}

func (app *Application) divideHandler(w http.ResponseWriter, r *http.Request) {
	app.Logger.Info("Request de divisão recebida", slog.String("metodo", r.Method), slog.String("caminho", r.URL.Path))

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
	numStr1 := r.Header.Get("Number1")
	num1, err := strconv.Atoi(numStr1)
	if err != nil {
		fmt.Fprint(w, "Erro: Número inválido (Digite apenas números inteiros)")
		return
	}
	numStr2 := r.Header.Get("Number2")
	num2, err := strconv.Atoi(numStr2)
	if err != nil {
		fmt.Fprint(w, "Erro: Número inválido (Digite apenas números inteiros)")
		return
	}

	if num2 == 0 {
		_, err := fmt.Fprint(w, "Erro: Divisão por zero não é permitida.")
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
		}
		return
	}
	result := num1 / num2
	w.WriteHeader(http.StatusOK)
	_, err = fmt.Fprintf(w, "═══════════════════════════════════════\n        Resultado de %v / %v = %v\n═══════════════════════════════════════\n", num1, num2, result)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
}
