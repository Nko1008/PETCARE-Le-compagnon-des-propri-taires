
package main

import (
	"fmt"
	"html/template"
	"net/http"

	"petcare/handlers"
)

func accueil(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	tmpl, err := template.ParseFiles("templates/accueil.html")
	if err != nil {
		http.Error(w, "Erreur lors du chargement de la page : "+err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, nil)
}

func main() {
	http.HandleFunc("/", accueil)
	http.HandleFunc("/chiens", handlers.Chiens)
	http.HandleFunc("/chats", handlers.Chats)
	http.HandleFunc("/chien", handlers.DetailChien)
	http.HandleFunc("/chat", handlers.DetailChat)
	http.HandleFunc("/favori", handlers.GererFavori)
	http.HandleFunc("/favoris", handlers.FavorisPage)
	http.HandleFunc("/quiz", handlers.Quiz)

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	fmt.Println("PETCARE démarre sur http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Erreur serveur :", err)
	}
}