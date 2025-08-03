package mediastack

import "fmt"

type newsResponse struct {
	Pagination pagination `json:"pagination"`
	Data       []DataNews `json:"data"`
}

type sourcesResponse struct {
	Pagination pagination   `json:"pagination"`
	Data       []DataSource `json:"data"`
}

type pagination struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
	Count  int `json:"count"`
	Total  int `json:"total"`
}

type DataNews struct {
	Author      string `json:"author"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Url         string `json:"url"`
	Source      string `json:"source"`
	Image       string `json:"image"`
	Category    string `json:"category"`
	Language    string `json:"language"`
	Country     string `json:"country"`
	PublishedAt string `json:"published_at"`
}

type DataSource struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Country  string `json:"country"`
	Language string `json:"language"`
	Url      string `json:"url"`
}

func (d DataNews) Info() string {
	var result string
	result += fmt.Sprintf("Author: %s\n", d.Author)
	result += fmt.Sprintf("Title: %s\n", d.Title)
	result += fmt.Sprintf("Description: %s\n", d.Description)
	result += fmt.Sprintf("URL: %s\n", d.Url)
	result += fmt.Sprintf("Published at: %s\n", d.PublishedAt)
	return result
}

func (d DataSource) Info() string {
	var result string
	result += fmt.Sprintf("Code: %s\n", d.Code)
	result += fmt.Sprintf("Name: %s\n", d.Name)
	result += fmt.Sprintf("Category: %s\n", d.Category)
	result += fmt.Sprintf("Url: %s\n", d.Url)

	return result
}
