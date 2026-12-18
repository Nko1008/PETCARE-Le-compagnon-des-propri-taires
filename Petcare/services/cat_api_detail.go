
package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"petcare/models"
)

type reponseCatDetail struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	Origin       string `json:"origin"`
	LifeSpan     string `json:"life_span"`
	Temperament  string `json:"temperament"`
	Weight       struct {
		Metric string `json:"metric"`
	} `json:"weight"`
	Height struct {
		Metric string `json:"metric"`
	} `json:"height"`
	EnergyLevel   int `json:"energy_level"`
	Grooming      int `json:"grooming"`
	ChildFriendly int `json:"child_friendly"`
	DogFriendly   int `json:"dog_friendly"`
	Hypoallergenic int `json:"hypoallergenic"`
}

func extrairePlage(texte string) models.Plage {
	re := regexp.MustCompile(`\d+`)
	nombres := re.FindAllString(texte, -1)

	var plage models.Plage

	if len(nombres) > 0 {
		plage.Min, _ = strconv.Atoi(nombres[0])
		plage.Max = plage.Min
	}

	if len(nombres) > 1 {
		plage.Max, _ = strconv.Atoi(nombres[1])
	}

	return plage
}

func RecupererDetailsChat(nom string) (*models.DetailsRace, error) {

	urlAPI := "https://api.thecatapi.com/v1/breeds/search?q=" + url.QueryEscape(nom)

	client := http.Client{
		Timeout: 15 * time.Second,
	}

	req, err := http.NewRequest("GET", urlAPI, nil)
	if err != nil {
		return nil, err
	}

	apiKey := os.Getenv("CAT_API_KEY")

	if apiKey != "" {
		req.Header.Set("x-api-key", apiKey)
	}

	reponse, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("impossible de contacter The Cat API : %w", err)
	}
	defer reponse.Body.Close()

	if reponse.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("The Cat API a retourné le statut %d", reponse.StatusCode)
	}

	var resultats []reponseCatDetail

	err = json.NewDecoder(reponse.Body).Decode(&resultats)
	if err != nil {
		return nil, fmt.Errorf("erreur de lecture des données : %w", err)
	}

	nomRecherche := normaliserNomRace(nom)

	for _, race := range resultats {
		if normaliserNomRace(race.Name) == nomRecherche {

			details := &models.DetailsRace{
				Name:        race.Name,
				Description: race.Description,
				Life:        extrairePlage(race.LifeSpan),
				Origin: models.OrigineRace{
					Country: race.Origin,
				},
				MaleWeight: extrairePlage(race.Weight.Metric),
				MaleHeight: extrairePlage(race.Height.Metric),
				Traits: models.TraitsRace{
					Energy:           race.EnergyLevel,
					Grooming:         race.Grooming,
					GoodWithChildren: race.ChildFriendly,
					GoodWithDogs:     race.DogFriendly,
					Temperament:      strings.Split(race.Temperament, ", "),
				},
				Hypoallergenic: race.Hypoallergenic == 1,
			}

			return details, nil
		}
	}

	return nil, fmt.Errorf("aucune information trouvée pour la race %s", nom)
}
