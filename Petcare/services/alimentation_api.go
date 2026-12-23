package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"petcare/models"
)

const urlAlimentation = "https://world.openpetfoodfacts.org/api/v2/search?page_size=100"

// récupère collection produits alimentaires
func RecupererProduits() ([]models.Produit, error) {
	client := &http.Client{
		Timeout: 15 * time.Second,
	}

	//création requête HTTP
	requete, err := http.NewRequest(http.MethodGet, urlAlimentation, nil)
	if err != nil {
		return nil, err
	}

	requete.Header.Set("User-Agent", "PETCARE/1.0 (Projet etudiant Ynov)")
	requete.Header.Set("Accept", "application/json")

	// envoi requête à l'api
	reponse, err := client.Do(requete)
	if err != nil {
		return nil, fmt.Errorf("API alimentation inaccessible : %w", err)
	}

	defer reponse.Body.Close()

	//verif code de réponse HTTP
	if reponse.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("erreur API alimentation : code HTTP %d", reponse.StatusCode)
	}

	//conversion données JSON en Go
	var donnees models.ReponseProduits

	err = json.NewDecoder(reponse.Body).Decode(&donnees)
	if err != nil {
		return nil, fmt.Errorf("impossible de lire les produits : %w", err)
	}

	return donnees.Produits, nil
}
