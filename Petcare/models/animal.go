
package models

type Mesure struct {
	Imperial string `json:"imperial"`
	Metric   string `json:"metric"`
}

type ImageAnimal struct {
	ID     string `json:"id"`
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type Animal struct {
	ID                        string      `json:"id"`
	Name                      string      `json:"name"`
	Weight                    Mesure      `json:"weight"`
	Height                    Mesure      `json:"height"`
	Origin                    string      `json:"origin"`
	CountryCode               string      `json:"country_code"`
	LifeSpan                  string      `json:"life_span"`
	Temperament               string      `json:"temperament"`
	BredFor                   string      `json:"bred_for"`
	BreedGroup                string      `json:"breed_group"`
	Description               string      `json:"description"`
	History                   string      `json:"history"`
	PerfectFor                string      `json:"perfect_for"`
	FamilyFriendly             string      `json:"family_friendly"`
	GroomingType               string      `json:"grooming_type"`
	DailyExerciseTimeMinutes  string      `json:"daily_exercise_time_minutes"`
	ExerciseType               string      `json:"exercise_type"`
	SheddingReason             string      `json:"shedding_reason"`
	GoodWithOtherDogsContext  string      `json:"good_with_other_dogs_context"`
	BidabilityCharacteristics string      `json:"bidability_characteristics"`
	BarkingCharacteristics    string      `json:"barking_characteristics"`
	GroomingScore              int         `json:"grooming_score"`
	SheddingScore              int         `json:"shedding_score"`
	EnergyLevel                int         `json:"energy_level"`
	BarkingScore               int         `json:"barking_score"`
	Image                      ImageAnimal `json:"image"`

	Informations *DetailsRace `json:"-"`
}

type Plage struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

type OrigineRace struct {
	Country string `json:"country"`
	Region  string `json:"region"`
	Era     string `json:"era"`
}

type PelageRace struct {
	Type   string   `json:"type"`
	Length string   `json:"length"`
	Colors []string `json:"colors"`
}

type TraitsRace struct {
	Energy             int      `json:"energy"`
	Trainability       int      `json:"trainability"`
	Barking            int      `json:"barking"`
	Grooming           int      `json:"grooming"`
	Shedding           int      `json:"shedding"`
	Drooling           int      `json:"drooling"`
	GoodWithChildren   int      `json:"good_with_children"`
	GoodWithDogs       int      `json:"good_with_dogs"`
	GoodWithStrangers  int      `json:"good_with_strangers"`
	ApartmentFriendly  int      `json:"apartment_friendly"`
	ExerciseMinutes    int      `json:"exercise_minutes"`
	Temperament        []string `json:"temperament"`
}

type AttributionImage struct {
	Author     string `json:"author"`
	License    string `json:"license"`
	LicenseURL string `json:"license_url"`
	Source     string `json:"source"`
	SourceURL  string `json:"source_url"`
}

type ImageRace struct {
	ID          string            `json:"id"`
	URL         string            `json:"url"`
	Thumb       string            `json:"thumb"`
	Medium      string            `json:"medium"`
	Large       string            `json:"large"`
	Attribution AttributionImage  `json:"attribution"`
}

type SourceRace struct {
	URL   string `json:"url"`
	Title string `json:"title"`
}

type DetailsRace struct {
	Name          string        `json:"name"`
	Description   string        `json:"description"`
	Hypoallergenic bool         `json:"hypoallergenic"`
	Life          Plage         `json:"life"`
	MaleWeight    Plage         `json:"male_weight"`
	FemaleWeight  Plage         `json:"female_weight"`
	MaleHeight    Plage         `json:"male_height"`
	FemaleHeight  Plage         `json:"female_height"`
	Origin        OrigineRace   `json:"origin"`
	Coat          PelageRace    `json:"coat"`
	Traits        TraitsRace    `json:"traits"`
	OtherNames    []string      `json:"other_names"`
	RecognizedBy  []string      `json:"recognized_by"`
	Sources       []SourceRace  `json:"sources"`
	Images        []ImageRace   `json:"images"`
}
