
package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"petcare/models"
)

func RecupererChats() ([]models.Animal, error) {
	client := &http.Client{
		Timeout: 15 * time.Second,
	}

	req, err := http.NewRequest(
		"GET",
		"https://api.thecatapi.com/v1/breeds",
		nil,
	)
	if err != nil {
		return nil, err
	}

	apiKey := os.Getenv("CAT_API_KEY")

	if apiKey != "" {
		req.Header.Set("x-api-key", apiKey)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("erreur The Cat API : %s", resp.Status)
	}

	var chats []models.Animal

	err = json.NewDecoder(resp.Body).Decode(&chats)
	if err != nil {
		return nil, err
	}

	return chats, nil
}
