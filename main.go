package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gofiber/fiber/v2"
)

// Modèle
type Artist struct {
	ArtistId int    `json:"id"`
	Name     string `json:"name"`
}

func main() {
	// 1. Connexion BDD
	dsn := "user:password@tcp(db:3306)/chinook"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("❌ Connexion impossible : ", err)
	}
	fmt.Println("✅ Connecté à MariaDB !")

	
	insererDonneesDeTest(db)

	// API Fiber
	app := fiber.New()

	// CRUD ARTISTES

	app.Get("/artists", func(c *fiber.Ctx) error {
		rows, err := db.Query("SELECT ArtistId, Name FROM Artist")
		if err != nil {
			return c.Status(500).SendString(err.Error())
		}
		defer rows.Close()

		var artists []Artist
		for rows.Next() {
			var a Artist
			if err := rows.Scan(&a.ArtistId, &a.Name); err != nil {
				return c.Status(500).SendString(err.Error())
			}
			artists = append(artists, a)
		}
		return c.JSON(artists)
	})

	// CREATE
	app.Post("/artists", func(c *fiber.Ctx) error {
		a := new(Artist)
		if err := c.BodyParser(a); err != nil {
			return c.Status(400).SendString(err.Error())
		}

		res, err := db.Exec("INSERT INTO Artist (Name) VALUES (?)", a.Name)
		if err != nil {
			return c.Status(500).SendString(err.Error())
		}

		id, _ := res.LastInsertId()
		a.ArtistId = int(id)
		return c.Status(201).JSON(a)
	})

	// 3. UPDATE (Modifier un artiste par son ID)
	app.Put("/artists/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		a := new(Artist)
		if err := c.BodyParser(a); err != nil {
			return c.Status(400).SendString(err.Error())
		}

		_, err := db.Exec("UPDATE Artist SET Name = ? WHERE ArtistId = ?", a.Name, id)
		if err != nil {
			return c.Status(500).SendString(err.Error())
		}

		return c.SendString("Artiste mis à jour avec succès !")
	})

	// 4. DELETE (Supprimer un artiste par son ID)
	app.Delete("/artists/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		_, err := db.Exec("DELETE FROM Artist WHERE ArtistId = ?", id)
		if err != nil {
			return c.Status(500).SendString("Impossible de supprimer (peut-être lié à des albums ?)")
		}
		return c.SendString("Artiste supprimé !")
	})

	log.Fatal(app.Listen(":4000"))
}

// Fonction de remplissage (inchangée)
func insererDonneesDeTest(db *sql.DB) {
	var count int
	db.QueryRow("SELECT COUNT(*) FROM Artist").Scan(&count)
	if count == 0 {
		fmt.Println("🌱 Base vide : Insertion des données...")
		artists := []string{"AC/DC", "Accept", "Aerosmith", "Queen", "Metallica"}
		for _, name := range artists {
			db.Exec("INSERT INTO Artist (Name) VALUES (?)", name)
		}
		fmt.Println("✅ Données insérées !")
	}
}