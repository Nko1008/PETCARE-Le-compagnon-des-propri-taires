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
	Produits  []models.Produit
	Total     int
	Erreur    string
	Recherche string
}

func CorrespondRecherche(produit models.Produit, recherche string) bool {
	recherche = strings.ToLower(strings.TrimSpace(recherche))

	if recherche == "" {
		return true
	}

	nom := strings.ToLower(produit.Nom)
	marque := strings.ToLower(produit.Marque)
	ingredient := strings.ToLower(produit.PremierIngredient)

	return strings.Contains(nom, recherche) ||
		strings.Contains(marque, recherche) ||
		strings.Contains(ingredient, recherche)
}

func Alimentation(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")

		http.Error(
			w,
			"Méthode non autorisée",
			http.StatusMethodNotAllowed,
		)

		return
	}

	produits, err := services.RecupererProduits()

	recherche := strings.TrimSpace(
		r.URL.Query().Get("recherche"),
	)

	donnees := DonneesAlimentation{
		Recherche: recherche,
	}

	statut := http.StatusOK

	if err != nil {
		log.Println("Erreur API alimentation :", err)

		donnees.Erreur = "Les produits sont temporairement indisponibles."
		statut = http.StatusBadGateway

	} else {

		for _, produit := range produits {

			espece := produit.Espece()

			if espece != "Chien" && espece != "Chat" {
				continue
			}

			if strings.TrimSpace(produit.Nom) == "" {
				continue
			}

			if CorrespondRecherche(produit, recherche) {
				donnees.Produits = append(
					donnees.Produits,
					produit,
				)
			}
		}

		donnees.Total = len(donnees.Produits)
	}

	tmpl, err := template.ParseFiles(
		"templates/alimentation.html",
	)

	if err != nil {
		log.Println("Erreur chargement alimentation :", err)

		http.Error(
			w,
			"Erreur de chargement de la page.",
			http.StatusInternalServerError,
		)

		return
	}

	var contenu bytes.Buffer

	err = tmpl.Execute(&contenu, donnees)

	if err != nil {
		log.Println("Erreur template alimentation :", err)

		http.Error(
			w,
			"Erreur d'affichage de la page.",
			http.StatusInternalServerError,
		)

		return
	}

	w.Header().Set(
		"Content-Type",
		"text/html; charset=utf-8",
	)

	w.WriteHeader(statut)
	w.Write(contenu.Bytes())
}
