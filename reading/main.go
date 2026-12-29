package main

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"html/template"
	"strconv"
)

const DataPath ="/usr/share/data/"
const TemplatePath = DataPath + "templates/"
var reviewThumbnailTemplate = loadTemplate("review-thumbnail")

type ReviewThumbnailData struct {
	Name string `json:"name"`
	Type string `json:"type"`
	Author string `json:"author"`
	Rating string `json:"rating"`
}

type ReviewThumbnailLoadData struct {
	Page int `json:"page"`
	Reviews []ReviewThumbnailData `json:"reviews"`
}

var testReviewThumbnailLoadData = ReviewThumbnailLoadData{
	Page: 0,
	Reviews: []ReviewThumbnailData{
		{
			Name: "A Practical Guide to Evil #1",
			Author: "Erratic Errata",
			Rating: "100",
			Type: "Webnovel",
		},
	},
}

func main() {
	mux := http.NewServeMux()
	// Catch all for anything unsupported
	mux.HandleFunc("/", handleUnsupportedHttpRequest)
	// Handle requests for the scrolling thumbnails
	mux.HandleFunc("/v1/thumbnails/", handleReviewThumbnailsHttpRequest)
	http.ListenAndServe(":8080", mux)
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
	// now, convert page to an int via 
	page, err := strconv.Atoi(pageQuery[0])
	if err != nil {
		page = 0
	}
	testReviewThumbnailLoadData.Page = testReviewThumbnailLoadData.Page + 1
	fmt.Println("Getting Page:", page)
	var buf bytes.Buffer
	if err := reviewThumbnailTemplate.Execute(&buf, testReviewThumbnailLoadData); err != nil {
		fmt.Println("Failed to parse template:", err)
	} else {
		fmt.Fprintln(w, buf.String())
	}
}

