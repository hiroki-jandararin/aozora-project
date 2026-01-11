package main

import (
	"database/sql"
	"log"
	"strings"

	"github.com/hiroki-jandararin/aozora-search/scraper"
	"github.com/ikawaha/kagome-dict/ipa"
	"github.com/ikawaha/kagome/v2/tokenizer"
	_ "github.com/mattn/go-sqlite3"
)

func setupDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, err
	}
	
	queries := []string{
		`CREATE TABLE IF NOT EXISTS authors (
			author_id TEXT,
			author TEXT,
			PRIMARY KEY (author_id))`,
		`CREATE TABLE IF NOT EXISTS contents (
			author_id TEXT,
			title_id TEXT,
			title TEXT,
			content TEXT,
			PRIMARY KEY (author_id, title_id))`,
		`CREATE VIRTUAL TABLE IF NOT EXISTS contents_fts USING fts4(words)`,
	}
	for _, query := range queries {
		_, err := db.Exec(query)
		if err != nil {
			return nil, err
		}
	}
	return db, nil
}

func addEntry(db *sql.DB, entry *scraper.Entry, content string) error{
	_, err := db.Exec(`
		REPLACE INTO authors (author_id, author) VALUES (?, ?)`,
		entry.AuthorID,
		entry.Author,
	)
	if err != nil {
		return err
	}
	
	res, err := db.Exec(`
		REPLACE INTO contents (author_id, title_id, title, content) VALUES (?, ?, ?, ?)`,
		entry.AuthorID,
		entry.TitleID,
		entry.Title,
		content,
	)

	if err != nil {
		return err
	}

	docID, err := res.LastInsertId()
	if err != nil {
		return err
	}

	t, err := tokenizer.New(ipa.Dict(),tokenizer.OmitBosEos())
	if err != nil {
		return err
	}
	seg := t.Wakati(content)
	_, err = db.Exec(`
		INSERT INTO contents_fts(docid, words) values(?, ?)
		`,
		docID,
		strings.Join(seg, " "),
	)
	if err != nil {
		return err
	}
	return nil
}

func main(){
	db, err := setupDB("database.sqlite")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	listURL := "https://www.aozora.gr.jp/index_pages/person879.html"

	entries, err := scraper.FindEntries(listURL)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Found %d entries\n", len(entries))

	for _, entry := range entries {
		log.Printf("adding %+v\n", entry)
		content, err := scraper.ExtractText(entry.ZipURL)
		if err != nil {
			log.Printf("Error extracting text for entry %+v: %v\n", entry, err)
			continue
		}
		err = addEntry(db, &entry, content)
		if err != nil {
			log.Printf("Error adding entry %+v: %v\n", entry, err)
			continue
		}
	}
}