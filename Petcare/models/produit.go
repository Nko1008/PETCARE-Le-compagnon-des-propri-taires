package models

// Produit représente un produit alimentaire pour animaux.
type Produit struct {
	Code        string `json:"code"`
	Nom         string `json:"product_name"`
	Marque      string `json:"brands"`
	Categories  string `json:"categories"`
	Quantite    string `json:"quantity"`
	Pays        string `json:"countries"`
	Ingredients string `json:"ingredients_text"`
	ImageURL    string `json:"image_url"`
}

// ReponseProduits représente la collection renvoyée par l'API.
type ReponseProduits struct {
	Total    int       `json:"count"`
	Produits []Produit `json:"products"`
}
