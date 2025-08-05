package main

import (
	"database/sql"
	"html/template"
	"log"
	"net/http"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Note struct {
	Content   string
	Timestamp string
}

var tmpl = template.Must(template.New("index").Parse(`
<!DOCTYPE html>
<html>
<head>
	<title>Note App</title>
</head>
<body>
	<h1>Write a Note</h1>
	<form method="POST">
		<textarea name="content" rows="5" cols="50" required></textarea><br>
		<button type="submit">Save</button>
	</form>
	<hr>
	<h2>Previous Notes</h2>
	<ul>
		{{range .}}
			<li><strong>{{.Timestamp}}</strong>: {{.Content}}</li>
		{{else}}
			<li>No notes yet</li>
		{{end}}
	</ul>
</body>
</html>
`))

func main() {
	db, err := sql.Open("sqlite3", "./notes.db")
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS notes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		content TEXT NOT NULL,
		timestamp TEXT NOT NULL
	)`)
	if err != nil {
		log.Fatalf("Failed to create table: %v", err)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			content := r.FormValue("content")
			timestamp := time.Now().Format("2006-01-02 15:04:05")

			if content == "" {
				http.Error(w, "Content cannot be empty", http.StatusBadRequest)
				return
			}

			_, err := db.Exec(`INSERT INTO notes (content, timestamp) VALUES (?, ?)`, content, timestamp)
			if err != nil {
				http.Error(w, "Failed to save note", http.StatusInternalServerError)
				log.Printf("Insert error: %v", err)
				return
			}

			http.Redirect(w, r, "/", http.StatusSeeOther)
			return

		case http.MethodGet:
			rows, err := db.Query(`SELECT content, timestamp FROM notes ORDER BY id DESC`)
			if err != nil {
				http.Error(w, "Failed to retrieve notes", http.StatusInternalServerError)
				log.Printf("Select error: %v", err)
				return
			}
			defer rows.Close()

			var notes []Note
			for rows.Next() {
				var n Note
				if err := rows.Scan(&n.Content, &n.Timestamp); err == nil {
					notes = append(notes, n)
				}
			}

			if err := tmpl.Execute(w, notes); err != nil {
				log.Printf("Template execution error: %v", err)
			}
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	log.Println("Starting server on :80...")
	if err := http.ListenAndServe(":80", nil); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
