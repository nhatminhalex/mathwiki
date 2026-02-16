package main

import (
	"bytes"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gorilla/sessions"
	"github.com/yuin/goldmark"
)

var store = sessions.NewCookieStore([]byte("a-very-secret-key"))

// Page data structure updated to include Sidebar data
type Page struct {
	Title      string
	Content    interface{}
	IsLoggedIn bool
	Sidebars   map[string][]string // Grouped pages for the menu
}

type SearchResult struct {
	Title string
	Score int
}

// --- HELPERS ---

func getStatus(r *http.Request) bool {
	session, _ := store.Get(r, "session")
	auth, ok := session.Values["authenticated"].(bool)
	return ok && auth
}

// Reads the first line for "Category: Name"
func getCategory(filename string) string {
	content, err := os.ReadFile(filepath.Join("articles", filename))
	if err != nil || len(content) == 0 {
		return "General"
	}
	lines := strings.Split(string(content), "\n")
	if len(lines) > 0 && strings.HasPrefix(lines[0], "Category:") {
		return strings.TrimSpace(strings.TrimPrefix(lines[0], "Category:"))
	}
	return "General"
}

// Scans the folder to build the sidebar map
func getSidebarData() map[string][]string {
	files, _ := os.ReadDir("articles")
	data := make(map[string][]string)

	for _, f := range files {
		if strings.HasSuffix(f.Name(), ".md") {
			cat := getCategory(f.Name())
			title := strings.TrimSuffix(f.Name(), ".md")
			data[cat] = append(data[cat], title)
		}
	}
	// Sort titles within each category
	for cat := range data {
		sort.Strings(data[cat])
	}
	return data
}

func render(w http.ResponseWriter, tmpl string, p interface{}) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	t, _ := template.ParseFiles(tmpl)
	t.Execute(w, p)
}

// --- HANDLERS ---

func wikiHandler(w http.ResponseWriter, r *http.Request) {
	title := strings.TrimPrefix(r.URL.Path, "/wiki/")
	if title == "" {
		title = "Home"
	}

	body, err := os.ReadFile(filepath.Join("articles", title+".md"))
	if err != nil {
		if getStatus(r) {
			http.Redirect(w, r, "/edit/"+title, http.StatusFound)
		} else {
			http.Error(w, "Page not found", 404)
		}
		return
	}

	var buf bytes.Buffer
	goldmark.Convert(body, &buf)

	render(w, "layout.html", Page{
		Title:      title,
		Content:    template.HTML(buf.String()),
		IsLoggedIn: getStatus(r),
		Sidebars:   getSidebarData(), // Inject the auto-sorted sidebar data
	})
}

func searchHandler(w http.ResponseWriter, r *http.Request) {
	query := strings.ToLower(r.URL.Query().Get("q"))
	files, _ := os.ReadDir("articles")
	grouped := make(map[string][]SearchResult)

	for _, f := range files {
		content, _ := os.ReadFile(filepath.Join("articles", f.Name()))
		text := strings.ToLower(string(content))
		title := strings.TrimSuffix(f.Name(), ".md")
		cat := getCategory(f.Name())

		score := 0
		if strings.Contains(strings.ToLower(title), query) {
			score += 10
		}
		score += strings.Count(text, query)

		if score > 0 {
			grouped[cat] = append(grouped[cat], SearchResult{Title: title, Score: score})
		}
	}
	render(w, "search.html", Page{"Search", grouped, getStatus(r), getSidebarData()})
}

func editHandler(w http.ResponseWriter, r *http.Request) {
	title := strings.TrimPrefix(r.URL.Path, "/edit/")
	body, _ := os.ReadFile(filepath.Join("articles", title+".md"))
	render(w, "edit.html", Page{title, string(body), getStatus(r), nil})
}

func saveHandler(w http.ResponseWriter, r *http.Request) {
	title := strings.TrimPrefix(r.URL.Path, "/save/")
	content := r.FormValue("content")
	os.MkdirAll("articles", 0755)
	os.WriteFile(filepath.Join("articles", title+".md"), []byte(content), 0644)
	http.Redirect(w, r, "/wiki/"+title, http.StatusFound)
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" && r.FormValue("user") == "admin" && r.FormValue("pass") == "password123" {
		session, _ := store.Get(r, "session")
		session.Values["authenticated"] = true
		session.Save(r, w)
		http.Redirect(w, r, "/wiki/Home", http.StatusFound)
		return
	}
	render(w, "login.html", Page{"Login", nil, false, nil})
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
	session, _ := store.Get(r, "session")
	session.Values["authenticated"] = false
	session.Save(r, w)
	http.Redirect(w, r, "/wiki/Home", http.StatusFound)
}

func main() {
	os.MkdirAll("articles", 0755)
	http.HandleFunc("/wiki/", wikiHandler)
	http.HandleFunc("/search", searchHandler)
	http.HandleFunc("/edit/", editHandler)
	http.HandleFunc("/save/", saveHandler)
	http.HandleFunc("/login", loginHandler)
	http.HandleFunc("/logout", logoutHandler)
	http.HandleFunc("/create", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/edit/"+r.FormValue("title"), http.StatusFound)
	})

	fmt.Println("Wiki running at http://localhost:8080/wiki/Home")
	http.ListenAndServe(":8080", nil)
}
