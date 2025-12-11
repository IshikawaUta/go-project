package main

import (
	"fmt"
	"html/template"
	"net/http"
)

// Struktur data
type PortfolioData struct {
	Title       string
	Name        string
	Tagline     string
	Skills      []string
	Projects    []Project
	AboutText   string
	ContactInfo string
}

type Project struct {
	Name        string
	Description string
	Link        string
}

// Data Global untuk seluruh aplikasi
var globalData = PortfolioData{
	Title:   "NEON DREAMS - Cyberpunk Portfolio",
	Name:    "I. Uta - The Ghost in the Shell",
	Tagline: "CODE. HACK. BUILD. // Seeking the edge in the digital city.",
	Skills:  []string{"GoLang", "Bootstrap", "Microservices", "Neural Networks", "Security Audits"},
	Projects: []Project{
		{"Project Chimera", "A distributed microservice framework for secure data streaming.", "http://github.com/IshikawaUta/go-project"},
		{"Neon Marketplace", "Decentralized digital asset exchange prototype.", "http://github.com/IshikawaUta/go-project"},
	},
	AboutText:   "Initiated in the digital sprawl of Sector 7. Specialized in low-level systems manipulation and data retrieval. My core directive is to optimize, secure, and innovate the digital frontier. Trust is a luxury, code is law.",
	ContactInfo: "Communicate via secure channel: iu.ghost@shadowmail.net // PGP Key: 0x4A6F65",
}

// Fungsi pembantu untuk merender template
func renderTemplate(w http.ResponseWriter, tmpl string, data interface{}) {
	w.Header().Set("X-Powered-By", "GoLang")
	t, err := template.ParseFiles("templates/" + tmpl)
	if err != nil {
		http.Error(w, "Internal Server Error: Could not load template", http.StatusInternalServerError)
		fmt.Println("Template parsing error:", err)
		return
	}
	t.Execute(w, data)
}

// Handler untuk Halaman Utama
func indexHandler(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "index.html", globalData)
}

// Handler untuk Halaman About
func aboutHandler(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "about.html", globalData)
}

// Handler untuk Halaman Contact
func contactHandler(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "contact.html", globalData)
}


func main() {
	// --- Routing ---
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/about", aboutHandler)
	http.HandleFunc("/contact", contactHandler)

	// Serving File Statis
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// --- Memulai Server ---
	port := ":8080"
	fmt.Printf("Server berjalan di http://localhost%s\n", port)
	fmt.Println("Tekan CTRL+C untuk menghentikan.")
	
	err := http.ListenAndServe(port, nil)
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}