package main

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"html/template"
)

const DataPath ="/usr/share/data/"
const TemplatePath = DataPath + "templates/"
var reviewThumbnailTemplate = loadTemplate("review-thumbnail")

type ReviewThumbnailData struct {
	Name string `json:"name"`
	Author string `json:"author"`
	Rating string `json:"rating"`
}

type ReviewThumbnailLoadData struct {
	Reviews []ReviewThumbnailData `json:"reviews"`
}

var testReviewThumbnailLoadData = ReviewThumbnailLoadData{
	Reviews: []ReviewThumbnailData{
		{
			Name: "A Practical Guide to Evil #1",
			Author: "Erratic Errata",
			Rating: "100",
		},
	},
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleHttpRequest)
	http.ListenAndServe(":8080", mux)
}

func loadTemplate(templateName string) *template.Template {
	tmpl, err := naiveLoadTemplate(templateName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Template Error: %v\n", err)
		os.Exit(1)
	}
	return tmpl
}
func naiveLoadTemplate(templateName string) (tmpl *template.Template, err error) {
	var templateRaw []byte
	templateRaw, err = os.ReadFile(TemplatePath + templateName + ".html")
	if err != nil {
		return
	}
	fmt.Println(templateRaw)
	fmt.Println(string(templateRaw))
	templateString := string(templateRaw)
	tmpl, err = template.New("template").Parse(templateString)
	// if err != nil, then the following check will catch the error
	return
}

func handleHttpRequest(w http.ResponseWriter, r *http.Request) {
	fmt.Println("DataPath: %s, TemplatePath: %s\n", DataPath, TemplatePath)
	// query := r.URL.Query()
	// hostname := r.URL.Hostname()
	path := r.URL.Path
	switch path {
		case "/reviews/all":
			fmt.Printf("%s:Test Complex Request\n", path)
		case "/reviews":
			fmt.Printf("%s:Test Simple Request\n", path)
		default:
			fmt.Printf("%s:BAD REQUEST\n", path)
	}
	var buf bytes.Buffer
	if err := reviewThumbnailTemplate.Execute(&buf, testReviewThumbnailLoadData); err != nil {
		fmt.Println("Failed to parse template:", err)
	} else {
		fmt.Fprintln(w, buf.String())
	}
}
