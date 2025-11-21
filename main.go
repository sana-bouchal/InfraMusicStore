package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

// Modèles
type Artist struct {
	ArtistId int    `json:"id"`
	Name     string `json:"name"`
}

type Genre struct {
	GenreId int    `json:"id"`
	Name    string `json:"name"`
}

type Album struct {
	AlbumId  int    `json:"id"`
	Title    string `json:"title"`
	ArtistId int    `json:"artist_id"`
}

type Track struct {
	TrackId      int     `json:"id"`
	Name         string  `json:"name"`
	AlbumId      *int    `json:"album_id,omitempty"`
	MediaTypeId  int     `json:"media_type_id"`
	GenreId      *int    `json:"genre_id,omitempty"`
	Composer     string  `json:"composer,omitempty"`
	Milliseconds int     `json:"milliseconds"`
	Bytes        *int    `json:"bytes,omitempty"`
	UnitPrice    float64 `json:"unit_price"`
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

	// Insertion des données de test
	insererDonneesDeTest(db)

	// API Fiber
	app := fiber.New()
	
	// Middleware CORS
	app.Use(cors.New())

	// Route racine
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "InfraMusicStore API",
			"endpoints": fiber.Map{
				"artists": "/api/artists",
				"albums":  "/api/albums",
				"tracks":  "/api/tracks",
				"genres":  "/api/genres",
			},
		})
	})

	// ========== CRUD ARTISTS ==========
	
	// GET all artists
	app.Get("/api/artists", func(c *fiber.Ctx) error {
		rows, err := db.Query("SELECT ArtistId, Name FROM Artist")
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		var artists []Artist
		for rows.Next() {
			var a Artist
			if err := rows.Scan(&a.ArtistId, &a.Name); err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			artists = append(artists, a)
		}
		return c.JSON(artists)
	})

	// GET artist by ID
	app.Get("/api/artists/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		var a Artist
		err := db.QueryRow("SELECT ArtistId, Name FROM Artist WHERE ArtistId = ?", id).Scan(&a.ArtistId, &a.Name)
		if err == sql.ErrNoRows {
			return c.Status(404).JSON(fiber.Map{"error": "Artist not found"})
		}
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(a)
	})

	// POST create artist
	app.Post("/api/artists", func(c *fiber.Ctx) error {
		a := new(Artist)
		if err := c.BodyParser(a); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}

		res, err := db.Exec("INSERT INTO Artist (Name) VALUES (?)", a.Name)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		id, _ := res.LastInsertId()
		a.ArtistId = int(id)
		return c.Status(201).JSON(a)
	})

	// PUT update artist
	app.Put("/api/artists/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		a := new(Artist)
		if err := c.BodyParser(a); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}

		result, err := db.Exec("UPDATE Artist SET Name = ? WHERE ArtistId = ?", a.Name, id)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			return c.Status(404).JSON(fiber.Map{"error": "Artist not found"})
		}

		return c.JSON(fiber.Map{"message": "Artist updated successfully"})
	})

	// DELETE artist
	app.Delete("/api/artists/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		result, err := db.Exec("DELETE FROM Artist WHERE ArtistId = ?", id)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Cannot delete artist (may be linked to albums)"})
		}

		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			return c.Status(404).JSON(fiber.Map{"error": "Artist not found"})
		}

		return c.JSON(fiber.Map{"message": "Artist deleted successfully"})
	})

	// ========== CRUD ALBUMS ==========
	
	// GET all albums
	app.Get("/api/albums", func(c *fiber.Ctx) error {
		rows, err := db.Query("SELECT AlbumId, Title, ArtistId FROM Album")
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		var albums []Album
		for rows.Next() {
			var a Album
			if err := rows.Scan(&a.AlbumId, &a.Title, &a.ArtistId); err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			albums = append(albums, a)
		}
		return c.JSON(albums)
	})

	// GET album by ID
	app.Get("/api/albums/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		var a Album
		err := db.QueryRow("SELECT AlbumId, Title, ArtistId FROM Album WHERE AlbumId = ?", id).
			Scan(&a.AlbumId, &a.Title, &a.ArtistId)
		if err == sql.ErrNoRows {
			return c.Status(404).JSON(fiber.Map{"error": "Album not found"})
		}
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(a)
	})

	// POST create album
	app.Post("/api/albums", func(c *fiber.Ctx) error {
		a := new(Album)
		if err := c.BodyParser(a); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}

		res, err := db.Exec("INSERT INTO Album (Title, ArtistId) VALUES (?, ?)", a.Title, a.ArtistId)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		id, _ := res.LastInsertId()
		a.AlbumId = int(id)
		return c.Status(201).JSON(a)
	})

	// PUT update album
	app.Put("/api/albums/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		a := new(Album)
		if err := c.BodyParser(a); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}

		result, err := db.Exec("UPDATE Album SET Title = ?, ArtistId = ? WHERE AlbumId = ?", 
			a.Title, a.ArtistId, id)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			return c.Status(404).JSON(fiber.Map{"error": "Album not found"})
		}

		return c.JSON(fiber.Map{"message": "Album updated successfully"})
	})

	// DELETE album
	app.Delete("/api/albums/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		result, err := db.Exec("DELETE FROM Album WHERE AlbumId = ?", id)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Cannot delete album (may be linked to tracks)"})
		}

		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			return c.Status(404).JSON(fiber.Map{"error": "Album not found"})
		}

		return c.JSON(fiber.Map{"message": "Album deleted successfully"})
	})

	// ========== CRUD TRACKS ==========
	
	// GET all tracks
	app.Get("/api/tracks", func(c *fiber.Ctx) error {
		rows, err := db.Query(`SELECT TrackId, Name, AlbumId, MediaTypeId, GenreId, 
			Composer, Milliseconds, Bytes, UnitPrice FROM Track`)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		var tracks []Track
		for rows.Next() {
			var t Track
			if err := rows.Scan(&t.TrackId, &t.Name, &t.AlbumId, &t.MediaTypeId, &t.GenreId,
				&t.Composer, &t.Milliseconds, &t.Bytes, &t.UnitPrice); err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			tracks = append(tracks, t)
		}
		return c.JSON(tracks)
	})

	// GET track by ID
	app.Get("/api/tracks/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		var t Track
		err := db.QueryRow(`SELECT TrackId, Name, AlbumId, MediaTypeId, GenreId, 
			Composer, Milliseconds, Bytes, UnitPrice FROM Track WHERE TrackId = ?`, id).
			Scan(&t.TrackId, &t.Name, &t.AlbumId, &t.MediaTypeId, &t.GenreId,
				&t.Composer, &t.Milliseconds, &t.Bytes, &t.UnitPrice)
		if err == sql.ErrNoRows {
			return c.Status(404).JSON(fiber.Map{"error": "Track not found"})
		}
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(t)
	})

	// POST create track
	app.Post("/api/tracks", func(c *fiber.Ctx) error {
		t := new(Track)
		if err := c.BodyParser(t); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}

		res, err := db.Exec(`INSERT INTO Track (Name, AlbumId, MediaTypeId, GenreId, 
			Composer, Milliseconds, Bytes, UnitPrice) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			t.Name, t.AlbumId, t.MediaTypeId, t.GenreId, t.Composer, t.Milliseconds, t.Bytes, t.UnitPrice)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		id, _ := res.LastInsertId()
		t.TrackId = int(id)
		return c.Status(201).JSON(t)
	})

	// PUT update track
	app.Put("/api/tracks/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		t := new(Track)
		if err := c.BodyParser(t); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}

		result, err := db.Exec(`UPDATE Track SET Name = ?, AlbumId = ?, MediaTypeId = ?, 
			GenreId = ?, Composer = ?, Milliseconds = ?, Bytes = ?, UnitPrice = ? WHERE TrackId = ?`,
			t.Name, t.AlbumId, t.MediaTypeId, t.GenreId, t.Composer, t.Milliseconds, t.Bytes, t.UnitPrice, id)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			return c.Status(404).JSON(fiber.Map{"error": "Track not found"})
		}

		return c.JSON(fiber.Map{"message": "Track updated successfully"})
	})

	// DELETE track
	app.Delete("/api/tracks/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		result, err := db.Exec("DELETE FROM Track WHERE TrackId = ?", id)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			return c.Status(404).JSON(fiber.Map{"error": "Track not found"})
		}

		return c.JSON(fiber.Map{"message": "Track deleted successfully"})
	})

	// ========== CRUD GENRES ==========
	
	// GET all genres
	app.Get("/api/genres", func(c *fiber.Ctx) error {
		rows, err := db.Query("SELECT GenreId, Name FROM Genre")
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		var genres []Genre
		for rows.Next() {
			var g Genre
			if err := rows.Scan(&g.GenreId, &g.Name); err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
			genres = append(genres, g)
		}
		return c.JSON(genres)
	})

	// GET genre by ID
	app.Get("/api/genres/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		var g Genre
		err := db.QueryRow("SELECT GenreId, Name FROM Genre WHERE GenreId = ?", id).Scan(&g.GenreId, &g.Name)
		if err == sql.ErrNoRows {
			return c.Status(404).JSON(fiber.Map{"error": "Genre not found"})
		}
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(g)
	})

	// POST create genre
	app.Post("/api/genres", func(c *fiber.Ctx) error {
		g := new(Genre)
		if err := c.BodyParser(g); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}

		res, err := db.Exec("INSERT INTO Genre (Name) VALUES (?)", g.Name)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		id, _ := res.LastInsertId()
		g.GenreId = int(id)
		return c.Status(201).JSON(g)
	})

	// PUT update genre
	app.Put("/api/genres/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		g := new(Genre)
		if err := c.BodyParser(g); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}

		result, err := db.Exec("UPDATE Genre SET Name = ? WHERE GenreId = ?", g.Name, id)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			return c.Status(404).JSON(fiber.Map{"error": "Genre not found"})
		}

		return c.JSON(fiber.Map{"message": "Genre updated successfully"})
	})

	// DELETE genre
	app.Delete("/api/genres/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		result, err := db.Exec("DELETE FROM Genre WHERE GenreId = ?", id)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Cannot delete genre (may be linked to tracks)"})
		}

		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			return c.Status(404).JSON(fiber.Map{"error": "Genre not found"})
		}

		return c.JSON(fiber.Map{"message": "Genre deleted successfully"})
	})

	log.Fatal(app.Listen(":4000"))
}

// ========== FONCTION D'INSERTION DES DONNÉES DE TEST ==========
func insererDonneesDeTest(db *sql.DB) {
	var count int

	db.QueryRow("SELECT COUNT(*) FROM Artist").Scan(&count)
	if count > 0 {
		fmt.Println("✅ Données déjà présentes dans la base")
		return
	}

	fmt.Println("🌱 Base vide : Insertion des données de test...")

	// 1. INSERTION DE 10 GENRES
	genres := []string{
		"Rock", "Jazz", "Metal", "Alternative & Punk", "Blues",
		"Latin", "Classical", "Pop", "Hip Hop/Rap", "Electronic",
	}
	fmt.Println("📊 Insertion de", len(genres), "genres...")
	for _, name := range genres {
		db.Exec("INSERT INTO Genre (Name) VALUES (?)", name)
	}

	// 2. INSERTION DE 1 MEDIATYPE
	db.Exec("INSERT INTO MediaType (Name) VALUES (?)", "MPEG audio file")

	// 3. INSERTION DE 10 ARTISTES
	artists := []string{
		"AC/DC", "Accept", "Aerosmith", "Queen", "Metallica",
		"Iron Maiden", "Black Sabbath", "Led Zeppelin", "Deep Purple", "Nirvana",
	}
	fmt.Println("🎤 Insertion de", len(artists), "artistes...")
	for _, name := range artists {
		db.Exec("INSERT INTO Artist (Name) VALUES (?)", name)
	}

	// 4. INSERTION DE 15 ALBUMS
	albums := []struct {
		Title    string
		ArtistId int
	}{
		{"Back in Black", 1},
		{"Let There Be Rock", 1},
		{"For Those About to Rock", 1},
		{"Balls to the Wall", 2},
		{"Restless and Wild", 2},
		{"Big Ones", 3},
		{"A Night at the Opera", 4},
		{"News Of The World", 4},
		{"Master of Puppets", 5},
		{"Ride the Lightning", 5},
		{"The Number of the Beast", 6},
		{"Powerslave", 6},
		{"Paranoid", 7},
		{"Led Zeppelin IV", 8},
		{"Nevermind", 10},
	}
	fmt.Println("💿 Insertion de", len(albums), "albums...")
	for _, album := range albums {
		db.Exec("INSERT INTO Album (Title, ArtistId) VALUES (?, ?)", album.Title, album.ArtistId)
	}

	// 5. INSERTION DE 25 TRACKS
	tracks := []struct {
		Name         string
		AlbumId      int
		MediaTypeId  int
		GenreId      int
		Composer     string
		Milliseconds int
		UnitPrice    float64
	}{
		{"Hells Bells", 1, 1, 1, "Angus Young, Malcolm Young, Brian Johnson", 312000, 0.99},
		{"Shoot to Thrill", 1, 1, 1, "Angus Young, Malcolm Young, Brian Johnson", 317000, 0.99},
		{"Back in Black", 1, 1, 1, "Angus Young, Malcolm Young, Brian Johnson", 255000, 0.99},
		{"Let There Be Rock", 2, 1, 1, "Angus Young, Malcolm Young, Bon Scott", 367000, 0.99},
		{"For Those About to Rock", 3, 1, 1, "Angus Young, Malcolm Young", 343000, 0.99},
		{"Balls to the Wall", 4, 1, 3, "Accept", 342000, 0.99},
		{"Fast as a Shark", 4, 1, 3, "Accept", 230000, 0.99},
		{"Restless and Wild", 5, 1, 3, "Accept", 252000, 0.99},
		{"Dream On", 6, 1, 1, "Steven Tyler", 265000, 0.99},
		{"Sweet Emotion", 6, 1, 1, "Steven Tyler, Tom Hamilton", 250000, 0.99},
		{"Bohemian Rhapsody", 7, 1, 1, "Freddie Mercury", 355000, 0.99},
		{"You're My Best Friend", 7, 1, 1, "John Deacon", 170000, 0.99},
		{"We Will Rock You", 8, 1, 1, "Brian May", 122000, 0.99},
		{"We Are the Champions", 8, 1, 1, "Freddie Mercury", 179000, 0.99},
		{"Master of Puppets", 9, 1, 3, "Metallica", 515000, 0.99},
		{"Battery", 9, 1, 3, "Metallica", 312000, 0.99},
		{"Fade to Black", 10, 1, 3, "Metallica", 418000, 0.99},
		{"For Whom the Bell Tolls", 10, 1, 3, "Metallica", 309000, 0.99},
		{"The Number of the Beast", 11, 1, 3, "Steve Harris", 290000, 0.99},
		{"Run to the Hills", 11, 1, 3, "Steve Harris", 228000, 0.99},
		{"Aces High", 12, 1, 3, "Steve Harris", 271000, 0.99},
		{"Paranoid", 13, 1, 3, "Black Sabbath", 170000, 0.99},
		{"Iron Man", 13, 1, 3, "Black Sabbath", 355000, 0.99},
		{"Stairway to Heaven", 14, 1, 1, "Jimmy Page, Robert Plant", 482000, 0.99},
		{"Smells Like Teen Spirit", 15, 1, 4, "Kurt Cobain", 301000, 0.99},
	}
	fmt.Println("🎵 Insertion de", len(tracks), "tracks...")
	for _, track := range tracks {
		db.Exec(`INSERT INTO Track (Name, AlbumId, MediaTypeId, GenreId, Composer, Milliseconds, UnitPrice) 
				 VALUES (?, ?, ?, ?, ?, ?, ?)`,
			track.Name, track.AlbumId, track.MediaTypeId, track.GenreId,
			track.Composer, track.Milliseconds, track.UnitPrice)
	}

	fmt.Println("✅ Données de test insérées avec succès !")
	fmt.Println("   - 10 Genres")
	fmt.Println("   - 10 Artistes")
	fmt.Println("   - 15 Albums")
	fmt.Println("   - 25 Tracks")
	fmt.Println("   Total : 60 entrées dans 4 tables !")
}