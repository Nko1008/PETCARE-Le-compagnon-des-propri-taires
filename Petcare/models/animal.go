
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
	ID                       string      `json:"id"`
	Name                     string      `json:"name"`
	Weight                   Mesure      `json:"weight"`
	Height                   Mesure      `json:"height"`
	Origin                   string      `json:"origin"`
	CountryCode              string      `json:"country_code"`
	LifeSpan                 string      `json:"life_span"`
	Temperament              string      `json:"temperament"`
	BredFor                  string      `json:"bred_for"`
	BreedGroup               string      `json:"breed_group"`
	Description              string      `json:"description"`
	History                  string      `json:"history"`
	PerfectFor               string      `json:"perfect_for"`
	FamilyFriendly            string      `json:"family_friendly"`
	GroomingType              string      `json:"grooming_type"`
	DailyExerciseTimeMinutes string      `json:"daily_exercise_time_minutes"`
	ExerciseType              string      `json:"exercise_type"`
	SheddingReason            string      `json:"shedding_reason"`
	GoodWithOtherDogsContext string      `json:"good_with_other_dogs_context"`
	BidabilityCharacteristics string     `json:"bidability_characteristics"`
	BarkingCharacteristics    string     `json:"barking_characteristics"`
	GroomingScore             int         `json:"grooming_score"`
	SheddingScore             int         `json:"shedding_score"`
	EnergyLevel               int         `json:"energy_level"`
	BarkingScore              int         `json:"barking_score"`
	Image                     ImageAnimal `json:"image"`
}
