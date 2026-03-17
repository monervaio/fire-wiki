package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"regexp"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB
var tmpl *template.Template

func initDB() error {
	var err error
	db, err = sql.Open("sqlite3", "/storage/wiki.db")
	if err != nil {
		return err
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS pages (
			title TEXT PRIMARY KEY,
			content TEXT NOT NULL
		)
	`)
	return err
}

type Page struct {
	Title   string
	Content string
	HTML    template.HTML
}

func parseWikiLinks(content string) template.HTML {
	linkRegex := regexp.MustCompile(`\[\[([^\]]+)\]\]`)
	result := linkRegex.ReplaceAllStringFunc(content, func(match string) string {
		title := strings.Trim(match, "[]")
		return fmt.Sprintf(`<a href="/page/%s">%s</a>`, title, title)
	})
	return template.HTML(result)
}

func viewHandler(w http.ResponseWriter, r *http.Request) {
	title := strings.TrimPrefix(r.URL.Path, "/page/")
	if title == "" {
		http.Redirect(w, r, "/page/Home", http.StatusFound)
		return
	}

	var content string
	err := db.QueryRow("SELECT content FROM pages WHERE title = ?", title).Scan(&content)
	if err == sql.ErrNoRows {
		http.Redirect(w, r, "/edit/"+title, http.StatusFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	page := Page{
		Title:   title,
		Content: content,
		HTML:    parseWikiLinks(content),
	}

	if err := tmpl.ExecuteTemplate(w, "view.html", page); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func editHandler(w http.ResponseWriter, r *http.Request) {
	title := strings.TrimPrefix(r.URL.Path, "/edit/")

	var content string
	_ = db.QueryRow("SELECT content FROM pages WHERE title = ?", title).Scan(&content)

	page := Page{
		Title:   title,
		Content: content,
	}

	if err := tmpl.ExecuteTemplate(w, "edit.html", page); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func saveHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	title := strings.TrimPrefix(r.URL.Path, "/save/")
	content := r.FormValue("content")

	_, err := db.Exec(
		"INSERT INTO pages (title, content) VALUES (?, ?) ON CONFLICT(title) DO UPDATE SET content = ?",
		title, content, content,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/page/"+title, http.StatusFound)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	err := db.Ping()
	if err != nil {
		http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func init() {
	tmpl = template.Must(template.ParseGlob("templates/*.html"))
}

func main() {
	if err := initDB(); err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	http.HandleFunc("/up", healthHandler)
	http.HandleFunc("/page/", viewHandler)
	http.HandleFunc("/edit/", editHandler)
	http.HandleFunc("/save/", saveHandler)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/page/Home", http.StatusFound)
	})

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
