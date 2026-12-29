package main

import (
	"bytes"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strings"
	"strconv"
)

const ThumbnailPageLen = 3
const DataPath = "/usr/share/data/"
const TemplatePath = DataPath + "templates/"
const ReviewDbPath = DataPath + "reviews.csv"

var reviewThumbnailTemplate = loadTemplate("review-thumbnail")
var reviewData []ReviewData

// load in the database on startup using csv format
// should be able to load it directly into this format

type ReviewData struct {
	Type       string
	Name       string
	Author     string
	Rating     string
	HtmlPath   string
	ReadDate   string
	ReviewDate string
}

type ReviewThumbnailLoadData struct {
	Page    int
	Reviews []ReviewData
}

func main() {
	initDb()
	mux := http.NewServeMux()
	// Catch all for anything unsupported
	mux.HandleFunc("/", handleUnsupportedHttpRequest)
	// Handle requests for the scrolling thumbnails
	mux.HandleFunc("/v1/thumbnails/", handleReviewThumbnailsHttpRequest)
	http.ListenAndServe(":8080", mux)
}

// Database Loading

func newEmptyReviewData() ReviewData {
	return ReviewData{
		Type: "Imaginary",
		Name: "Where is",
		Author: "Nobody",
		Rating: "10",
		HtmlPath: "test.html",
		ReadDate: "Ancient History",
		ReviewDate: "Tomorrow",
	}
}

func initDb () {
	// First, open and read in the whole file
	// Second, figure out which CSV Tag corresponds to which DB tag
	csvBytes, err := os.ReadFile(ReviewDbPath)
	if err != nil {
		// Throw an immediate error!
		fmt.Fprintf(os.Stderr, "DB Error: %v\n", err)
		os.Exit(1)
	}
	first := true
	for line := range strings.Lines(string(csvBytes)) {
		if first {
			first = false
			continue
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Split(line, ",")
		data := newEmptyReviewData()
		if fields[0] != "" {
			data.Type = fields[0]
		}
		if fields[1] != "" {
			data.Name = fields[1]
		}
		if fields[2] != "" {
			data.Author = fields[2]
		}
		if fields[3] != "" {
			data.Rating = fields[3]
		}
		if fields[4] != "" {
			data.HtmlPath = fields[4]
		}
		if fields[5] != "" {
			data.ReadDate = fields[5]
		}
		if fields[6] != "" {
			data.ReviewDate = fields[6]
		}
		reviewData = append(reviewData, data)
	}
}

// TEMPLATE LOADING

func loadTemplate(templateName string) *template.Template {
	tmpl, err := naiveLoadTemplate(templateName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Template Error: %v\n", err)
		os.Exit(1)
	}
	return tmpl
}
func naiveLoadTemplate(templateName string) (tmpl *template.Template, err error) {
	funcMap := template.FuncMap{
		"add": func(a, b int) int {
			return a + b
		},
	}
	var templateRaw []byte
	templateRaw, err = os.ReadFile(TemplatePath + templateName + ".html")
	if err != nil {
		return
	}
	tmpl, err = template.New("template").Funcs(funcMap).Parse(string(templateRaw))
	// if err != nil, then the following check will catch the error
	return
}

// HTTP REQUEST HANDLERS

func writeErrorResponse(w http.ResponseWriter,
	query map[string][]string, path string) {
	fmt.Println("Bad Query Path:", path, "Query:", query)
	fmt.Fprintf(w, "<h1>Bad Request: %s (%+v)</h1>\n", path, query)
}

func handleUnsupportedHttpRequest(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	path := r.URL.Path
	writeErrorResponse(w, query, path)
}

func handleReviewThumbnailsHttpRequest(w http.ResponseWriter, r *http.Request) {
	// DEBUG CODE TO CONTINUALLY RELOAD THE TEMPLATE FOR FASTER ITERATION:
	reviewThumbnailTemplate = loadTemplate("review-thumbnail")

	query := r.URL.Query()
	// if page is not defined, page is 0
	pageQuery, ok := query["page"]
	if !ok || len(pageQuery) <= 0 {
		writeErrorResponse(w, query, r.URL.Path)
		return
	}
	// I have N reviews, I am asking for page n
	// Page 0 spans reviews 0 to PageLength-1
	// Page 1 spans reviews PageLength * 1 to Pagelength * 1 + pagelength - 1
	// Page n spans reviews PL * n to PL * (n+1) - 1
	// count = max(N - PL * n, 0)
	// if upper bound > n, we have no reviews to display. Proceed with empty array
		// and count 0
	// now, convert page to an int via
	page, err := strconv.Atoi(pageQuery[0])
	if err != nil {
		page = 0
	}
	data := ReviewThumbnailLoadData {
		Page: page,
		Reviews: []ReviewData{},
	}
	lowerBound := page * ThumbnailPageLen
	count := max(min(len(reviewData) - lowerBound, ThumbnailPageLen), 0)
	if count > 0 {
		data.Reviews = reviewData[lowerBound:lowerBound + count]
	}
	var buf bytes.Buffer
	if err := reviewThumbnailTemplate.Execute(&buf, data); err != nil {
		fmt.Println("Failed to parse template:", err)
	} else {
		fmt.Fprintln(w, buf.String())
	}
}
