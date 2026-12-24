package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"petcare/models"
)

const urlAlimentation = "https://tabular-api.data.gouv.fr/api/resources/0b88c197-28e6-4399-808c-76c117cf79e9/data/json/"

func RecupererProduits() ([]models.Produit, error) {
	client := &http.Client{
		Timeout: 15 * time.Second,
	}

	requete, err := http.NewRequest(
		http.MethodGet,
		urlAlimentation,
		nil,
	)

	if err != nil {
		return nil, err
	}

	requete.Header.Set(
		"User-Agent",
		"PETCARE/1.0 (Projet etudiant Ynov)",
	)

	requete.Header.Set("Accept", "application/json")

	reponse, err := client.Do(requete)

	if err != nil {
		return nil, fmt.Errorf(
			"API alimentation inaccessible : %w",
			err,
		)
	}

	defer reponse.Body.Close()

	if reponse.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"erreur API alimentation : code HTTP %d",
			reponse.StatusCode,
		)
	}

	var produits []models.Produit

	err = json.NewDecoder(reponse.Body).Decode(&produits)

	if err != nil {
		return nil, fmt.Errorf(
			"impossible de lire les produits : %w",
			err,
		)
	}

	return produits, nil
}
