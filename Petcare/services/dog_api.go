package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"petcare/models"
)

func RecupererChiens() ([]models.Animal, error) {
	cleAPI := os.Getenv("DOG_API_KEY")

	if cleAPI == "" {
		return nil, fmt.Errorf("clé API DOG_API_KEY manquante")
	}

	url := "https://api.thedogapi.com/v1/breeds"

	client := http.Client{
		Timeout: 15 * time.Second,
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("x-api-key", cleAPI)

	reponse, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer reponse.Body.Close()

	if reponse.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("erreur API : statut %d", reponse.StatusCode)
	}

	var chiens []models.Animal

	err = json.NewDecoder(reponse.Body).Decode(&chiens)
	if err != nil {
		return nil, err
	}

	return chiens, nil
}
