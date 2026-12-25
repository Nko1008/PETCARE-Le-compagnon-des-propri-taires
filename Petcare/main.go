package main

import (
	"fmt"
	"html/template"
	"net/http"

	"petcare/handlers"
	"petcare/services"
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
	err := services.InitialiserDatabase()
	if err != nil {
		fmt.Println("Erreur lors de l'initialisation de la base de données :", err)
		return
	}
	defer services.DB.Close()

	http.HandleFunc("/", accueil)
	http.HandleFunc("/chiens", handlers.Chiens)
	http.HandleFunc("/chats", handlers.Chats)
	http.HandleFunc("/chien", handlers.DetailChien)
	http.HandleFunc("/chat", handlers.DetailChat)
	http.HandleFunc("/favori", handlers.GererFavori)
	http.HandleFunc("/favoris", handlers.FavorisPage)
	http.HandleFunc("/quiz", handlers.Quiz)
	http.HandleFunc("/mon-animal", handlers.MonAnimal)
	http.HandleFunc("/ajouter-animal", handlers.AjouterAnimal)
	http.HandleFunc("/animal", handlers.DetailAnimal)
	http.HandleFunc("/poids", handlers.SuiviPoids)
	http.HandleFunc("/vaccinations", handlers.VaccinationsPage)
	http.HandleFunc("/traitements", handlers.TraitementsPage)
	http.HandleFunc("/rendez-vous", handlers.RendezVousPage)

	http.HandleFunc("/inscription", handlers.Inscription)
	http.HandleFunc("/connexion", handlers.Connexion)
	http.HandleFunc("/deconnexion", handlers.Deconnexion)

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	fmt.Println("PETCARE démarre sur http://localhost:8080")

	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Erreur serveur :", err)
	}
}
