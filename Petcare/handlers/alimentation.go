package handlers

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"strings"

	"petcare/models"
	"petcare/services"
)

type DonneesAlimentation struct {
	Produits []models.Produit
	Total    int
	Erreur   string
}

func Alimentation(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	produits, err := services.RecupererProduits()
	donnees := DonneesAlimentation{}
	statut := http.StatusOK

	// Gestion des erreurs de l'API.
	if err != nil {
		log.Println(err)
		donnees.Erreur = "Les produits sont temporairement indisponibles."
		statut = http.StatusBadGateway
	} else {

		for _, produit := range produits {
			if strings.TrimSpace(produit.Nom) != "" &&
				strings.TrimSpace(produit.Code) != "" {
				donnees.Produits = append(donnees.Produits, produit)
			}
		}

		donnees.Total = len(donnees.Produits)
	}

	tmpl, err := template.ParseFiles("templates/alimentation.html")
	if err != nil {
		http.Error(w, "Erreur de chargement de la page.", http.StatusInternalServerError)
		return
	}

	var contenu bytes.Buffer

	err = tmpl.Execute(&contenu, donnees)
	if err != nil {
		http.Error(w, "Erreur d'affichage de la page.", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statut)
	w.Write(contenu.Bytes())
}
