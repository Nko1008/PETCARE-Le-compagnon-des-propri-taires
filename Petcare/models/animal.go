package models

type Mesure struct {
	Imperial string `json:"imperial"`
	Metric   string `json:"metric"`
}

type ImageAnimal struct {
	URL string `json:"url"`
}

type Animal struct {
	ID          int         `json:"id"`
	Name        string      `json:"name"`
	Weight      Mesure      `json:"weight"`
	Height      Mesure      `json:"height"`
	Origin      string      `json:"origin"`
	LifeSpan    string      `json:"life_span"`
	Temperament string      `json:"temperament"`
	BredFor     string      `json:"bred_for"`
	BreedGroup  string      `json:"breed_group"`
	Image       ImageAnimal `json:"image"`
}
