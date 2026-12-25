package handlers

import (
	"crypto/rand"
	
	"encoding/hex"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"petcare/services"

	"golang.org/x/crypto/bcrypt"
)

const dureeSession = 7 * 24 * time.Hour

func genererToken() (string, error) {
	octets := make([]byte, 32)

	_, err := rand.Read(octets)
	if err != nil {
		return "", err
	}

	return hex.EncodeToString(octets), nil
}

func creerSession(w http.ResponseWriter, utilisateurID int64) error {
	token, err := genererToken()
	if err != nil {
		return err
	}

	expiration := time.Now().Add(dureeSession)

	_, err = services.DB.Exec(`
		DELETE FROM sessions
		WHERE datetime(expiration) <= datetime('now')
	`)
	if err != nil {
		return err
	}

	_, err = services.DB.Exec(`
		INSERT INTO sessions (utilisateur_id, token, expiration)
		VALUES (?, ?, ?)
	`, utilisateurID, token, expiration.Format(time.RFC3339))
	if err != nil {
		return err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "petcare_session",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   false,
		MaxAge:   int(dureeSession.Seconds()),
	})

	return nil
}

func UtilisateurConnecte(r *http.Request) (int64, bool) {
	cookie, err := r.Cookie("petcare_session")
	if err != nil {
		return 0, false
	}

	var utilisateurID int64

	err = services.DB.QueryRow(`
		SELECT utilisateur_id
		FROM sessions
		WHERE token = ?
		AND datetime(expiration) > datetime('now')
	`, cookie.Value).Scan(&utilisateurID)

	if err != nil {
		return 0, false
	}

	return utilisateurID, true
}

func Inscription(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		http.ServeFile(w, r, "templates/inscription.html")
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	motDePasse := r.FormValue("mot_de_passe")
	confirmation := r.FormValue("confirmation")

	adresse, err := mail.ParseAddress(email)
	if err != nil || adresse.Address != email {
		http.Error(w, "Adresse e-mail invalide.", http.StatusBadRequest)
		return
	}

	if len(motDePasse) < 8 {
		http.Error(w, "Le mot de passe doit contenir au moins 8 caractères.", http.StatusBadRequest)
		return
	}

	if motDePasse != confirmation {
		http.Error(w, "Les mots de passe ne correspondent pas.", http.StatusBadRequest)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(motDePasse), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Impossible de sécuriser le mot de passe.", http.StatusInternalServerError)
		return
	}

	resultat, err := services.DB.Exec(`
		INSERT INTO utilisateurs (email, mot_de_passe)
		VALUES (?, ?)
	`, email, string(hash))

	if err != nil {
		http.Error(w, "Cette adresse e-mail est peut-être déjà utilisée.", http.StatusConflict)
		return
	}

	utilisateurID, err := resultat.LastInsertId()
	if err != nil {
		http.Error(w, "Impossible de récupérer le compte créé.", http.StatusInternalServerError)
		return
	}

	err = creerSession(w, utilisateurID)
	if err != nil {
		http.Error(w, "Le compte est créé, mais la connexion a échoué.", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/mon-animal", http.StatusSeeOther)
}

func Connexion(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		http.ServeFile(w, r, "templates/connexion.html")
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	motDePasse := r.FormValue("mot_de_passe")

	var utilisateurID int64
	var hash string

	err := services.DB.QueryRow(`
		SELECT id, mot_de_passe
		FROM utilisateurs
		WHERE email = ?
	`, email).Scan(&utilisateurID, &hash)

	if err != nil {
		http.Error(w, "Adresse e-mail ou mot de passe incorrect.", http.StatusUnauthorized)
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(hash), []byte(motDePasse))
	if err != nil {
		http.Error(w, "Adresse e-mail ou mot de passe incorrect.", http.StatusUnauthorized)
		return
	}

	err = creerSession(w, utilisateurID)
	if err != nil {
		http.Error(w, "Impossible de créer la session.", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/mon-animal", http.StatusSeeOther)
}

func Deconnexion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	cookie, err := r.Cookie("petcare_session")
	if err == nil {
		_, _ = services.DB.Exec(`
			DELETE FROM sessions WHERE token = ?
		`, cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "petcare_session",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})

	http.Redirect(w, r, "/mon-animal", http.StatusSeeOther)
}