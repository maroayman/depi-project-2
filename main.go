package main

import (
	"html/template"
	"log"
	"net/http"
	"time"

	"database/sql"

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
		{{end}}
	</ul>
</body>
</html>
`))

func main() {
	db, err := sql.Open("sqlite3", "./notes.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS notes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		content TEXT,
		timestamp TEXT
	)`)
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			content := r.FormValue("content")
			timestamp := time.Now().Format("2006-01-02 15:04:05")
			_, err := db.Exec(`INSERT INTO notes (content, timestamp) VALUES (?, ?)`, content, timestamp)
			if err != nil {
				http.Error(w, "Failed to save note", http.StatusInternalServerError)
				return
			}
		}

		rows, err := db.Query(`SELECT content, timestamp FROM notes ORDER BY id DESC`)
		if err != nil {
			http.Error(w, "Failed to retrieve notes", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var notes []Note
		for rows.Next() {
			var n Note
			if err := rows.Scan(&n.Content, &n.Timestamp); err != nil {
				continue
			}
			notes = append(notes, n)
		}

		tmpl.Execute(w, notes)
	})

	port := ":80"
	log.Println("Server started on port", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal("ListenAndServe:", err)
	}
}
