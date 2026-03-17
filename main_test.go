package main

import (
	"database/sql"
	"html/template"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

func TestParseWikiLinks(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{
			input:    "Hello [[World]]!",
			expected: `Hello <a href="/page/World">World</a>!`,
		},
		{
			input:    "See [[About]] or [[Contact]] pages",
			expected: `See <a href="/page/About">About</a> or <a href="/page/Contact">Contact</a> pages`,
		},
		{
			input:    "No links here",
			expected: "No links here",
		},
	}

	for _, tt := range tests {
		result := parseWikiLinks(tt.input)
		if string(result) != tt.expected {
			t.Errorf("parseWikiLinks(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestHealthHandler(t *testing.T) {
	tmpDir := t.TempDir()
	var err error
	db, err = sql.Open("sqlite3", tmpDir+"/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS pages (title TEXT PRIMARY KEY, content TEXT NOT NULL)`)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest("GET", "/up", nil)
	w := httptest.NewRecorder()
	healthHandler(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
}

func TestViewHandler(t *testing.T) {
	tmpDir := t.TempDir()
	var err error
	db, err = sql.Open("sqlite3", tmpDir+"/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS pages (title TEXT PRIMARY KEY, content TEXT NOT NULL)`)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec("INSERT INTO pages (title, content) VALUES (?, ?)", "TestPage", "Test content with [[Link]]")
	if err != nil {
		t.Fatal(err)
	}

	tmpl = template.Must(template.New("view.html").Parse(`<div>{{.HTML}}</div>`))

	req := httptest.NewRequest("GET", "/page/TestPage", nil)
	w := httptest.NewRecorder()

	http.HandlerFunc(viewHandler).ServeHTTP(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	if !strings.Contains(string(body), "Test content") {
		t.Errorf("Expected body to contain 'Test content', got %s", body)
	}

	if !strings.Contains(string(body), `<a href="/page/Link">Link</a>`) {
		t.Errorf("Expected body to contain converted link, got %s", body)
	}
}

func TestEditHandler(t *testing.T) {
	tmpDir := t.TempDir()
	var err error
	db, err = sql.Open("sqlite3", tmpDir+"/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS pages (title TEXT PRIMARY KEY, content TEXT NOT NULL)`)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec("INSERT INTO pages (title, content) VALUES (?, ?)", "TestPage", "Existing content")
	if err != nil {
		t.Fatal(err)
	}

	tmpl = template.Must(template.New("edit.html").Parse(`<form><textarea>{{.Content}}</textarea></form>`))

	req := httptest.NewRequest("GET", "/edit/TestPage", nil)
	w := httptest.NewRecorder()

	http.HandlerFunc(editHandler).ServeHTTP(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	if !strings.Contains(string(body), "Existing content") {
		t.Errorf("Expected body to contain 'Existing content', got %s", body)
	}
}

func TestSaveHandler(t *testing.T) {
	tmpDir := t.TempDir()
	var err error
	db, err = sql.Open("sqlite3", tmpDir+"/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS pages (title TEXT PRIMARY KEY, content TEXT NOT NULL)`)
	if err != nil {
		t.Fatal(err)
	}

	formData := strings.NewReader("content=New+page+content")
	req := httptest.NewRequest("POST", "/save/NewPage", formData)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()

	http.HandlerFunc(saveHandler).ServeHTTP(w, req)

	resp := w.Result()

	if resp.StatusCode != http.StatusFound {
		t.Errorf("Expected status 302, got %d", resp.StatusCode)
	}

	var content string
	err = db.QueryRow("SELECT content FROM pages WHERE title = ?", "NewPage").Scan(&content)
	if err != nil {
		t.Errorf("Failed to retrieve saved page: %v", err)
	}

	if content != "New page content" {
		t.Errorf("Expected content 'New page content', got '%s'", content)
	}
}

func TestSaveHandlerUpdate(t *testing.T) {
	tmpDir := t.TempDir()
	var err error
	db, err = sql.Open("sqlite3", tmpDir+"/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS pages (title TEXT PRIMARY KEY, content TEXT NOT NULL)`)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec("INSERT INTO pages (title, content) VALUES (?, ?)", "UpdatePage", "Old content")
	if err != nil {
		t.Fatal(err)
	}

	formData := strings.NewReader("content=Updated+content")
	req := httptest.NewRequest("POST", "/save/UpdatePage", formData)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()

	http.HandlerFunc(saveHandler).ServeHTTP(w, req)

	var content string
	err = db.QueryRow("SELECT content FROM pages WHERE title = ?", "UpdatePage").Scan(&content)
	if err != nil {
		t.Errorf("Failed to retrieve updated page: %v", err)
	}

	if content != "Updated content" {
		t.Errorf("Expected content 'Updated content', got '%s'", content)
	}
}

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}
