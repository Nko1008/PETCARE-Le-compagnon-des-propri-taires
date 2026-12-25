
package services

import (
	"database/sql"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitialiserDatabase() error {
	err := os.MkdirAll("data", 0755)
	if err != nil {
		return err
	}

	chemin := filepath.Join("data", "petcare.db")

	db, err := sql.Open("sqlite", chemin)
	if err != nil {
		return err
	}

	db.SetMaxOpenConns(1)

	err = db.Ping()
	if err != nil {
		db.Close()
		return err
	}

	_, err = db.Exec(`PRAGMA foreign_keys = ON`)
	if err != nil {
		db.Close()
		return err
	}

	requete := `
	CREATE TABLE IF NOT EXISTS utilisateurs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT NOT NULL UNIQUE,
		mot_de_passe TEXT NOT NULL,
		date_creation DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS animaux (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		utilisateur_id INTEGER NOT NULL,
		nom TEXT NOT NULL,
		espece TEXT NOT NULL,
		race TEXT,
		date_naissance TEXT,
		photo TEXT,
		date_creation DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (utilisateur_id) REFERENCES utilisateurs(id) ON DELETE CASCADE
	);
	CREATE TABLE IF NOT EXISTS sessions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    utilisateur_id INTEGER NOT NULL,
    token TEXT NOT NULL UNIQUE,
    expiration DATETIME NOT NULL,
    FOREIGN KEY (utilisateur_id) REFERENCES utilisateurs(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS poids (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    animal_id INTEGER NOT NULL,
    poids REAL NOT NULL,
    date_mesure TEXT NOT NULL,
    FOREIGN KEY (animal_id) REFERENCES animaux(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS vaccinations (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    animal_id INTEGER NOT NULL,
    nom_vaccin TEXT NOT NULL,
    date_vaccination TEXT NOT NULL,
    date_rappel TEXT,
    notes TEXT,
    FOREIGN KEY (animal_id) REFERENCES animaux(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS traitements (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    animal_id INTEGER NOT NULL,
    nom_traitement TEXT NOT NULL,
    date_debut TEXT NOT NULL,
    date_fin TEXT,
    notes TEXT,
    FOREIGN KEY (animal_id) REFERENCES animaux(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS rendez_vous (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    animal_id INTEGER NOT NULL,
    motif TEXT NOT NULL,
    date_rendez_vous TEXT NOT NULL,
    heure TEXT,
    veterinaire TEXT,
    notes TEXT,
    FOREIGN KEY (animal_id) REFERENCES animaux(id) ON DELETE CASCADE
);

	`


	_, err = db.Exec(requete)
	if err != nil {
		db.Close()
		return err
	}

	DB = db

	return nil
}
