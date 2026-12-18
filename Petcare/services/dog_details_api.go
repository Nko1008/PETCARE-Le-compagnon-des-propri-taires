
package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"petcare/models"
)

type reponseDogAPI struct {
	Data []struct {
		ID         string            `json:"id"`
		Attributes models.DetailsRace `json:"attributes"`
	} `json:"data"`
}

func normaliserNomRace(nom string) string {
	nom = strings.ToLower(strings.TrimSpace(nom))
	nom = strings.ReplaceAll(nom, "-", " ")
	nom = strings.Join(strings.Fields(nom), " ")

	return nom
}

func RecupererDetailsRace(nom string) (*models.DetailsRace, error) {

	url := "https://dogapi.dog/api/v2/breeds?page%5Bsize%5D=1000"

	client := http.Client{
		Timeout: 15 * time.Second,
	}

	reponse, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("impossible de contacter Dog API : %w", err)
	}
	defer reponse.Body.Close()

	if reponse.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Dog API a retourné le statut %d", reponse.StatusCode)
	}

	var resultat reponseDogAPI

	err = json.NewDecoder(reponse.Body).Decode(&resultat)
	if err != nil {
		return nil, fmt.Errorf("erreur de lecture des données : %w", err)
	}

	nomRecherche := normaliserNomRace(nom)

	for _, race := range resultat.Data {
		if normaliserNomRace(race.Attributes.Name) == nomRecherche {
			details := race.Attributes
			return &details, nil
		}
	}

	return nil, fmt.Errorf("aucune information trouvée pour la race %s", nom)
}
