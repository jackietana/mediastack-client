package mediastack

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const apiKey = "707ab7af0e3c28fc713393dd51016694"

type Client struct {
	client *http.Client
}

func NewClient(timeout time.Duration) (*Client, error) {
	if timeout == 0 {
		return nil, errors.New("timeout cannot be zero")
	}

	return &Client{
		client: &http.Client{
			Timeout: timeout,
		},
	}, nil
}

func (c *Client) Ping(url string) (string, error) {
	result := ""
	resp, err := c.client.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	result += fmt.Sprintf("Status Code: %d\n", resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	result += fmt.Sprintf("Body:\n%s\n", string(body))

	return result, nil
}

func (c *Client) GetNews(link string) ([]DataNews, error) {
	body, err := c.getBody(link)
	if err != nil {
		return nil, err
	}

	var nr newsResponse
	if err = json.Unmarshal(body, &nr); err != nil {
		return nil, err
	}

	return nr.Data, nil
}

func (c *Client) GetRandomNews(link string) (DataNews, error) {
	data, err := c.GetNews(link)
	if err != nil {
		return DataNews{}, err
	}

	if len(data) == 0 {
		return DataNews{}, errors.New("zero news retrieved")
	}

	return data[rand.Intn(len(data))], err
}

func (c *Client) GetSources(link string) ([]DataSource, error) {
	body, err := c.getBody(link)
	if err != nil {
		return nil, err
	}

	var sr sourcesResponse
	if err = json.Unmarshal(body, &sr); err != nil {
		return nil, err
	}

	return sr.Data, nil
}

func (c *Client) GetRandomSource(link string) (DataSource, error) {
	data, err := c.GetSources(link)
	if err != nil {
		return DataSource{}, err
	}

	if len(data) == 0 {
		return DataSource{}, errors.New("zero sources retrieved")
	}

	return data[rand.Intn(len(data))], err
}

func (c *Client) getBody(link string) ([]byte, error) {
	fullLink, err := c.generateLink(link)
	if err != nil {
		return nil, err
	}

	resp, err := c.client.Get(fullLink)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return body, err
}

func (c *Client) generateLink(link string) (string, error) {
	baseURL, err := url.Parse(link)
	if err != nil {
		return "", err
	}

	strSlice := strings.Split(baseURL.String(), "/")
	endpoint := strSlice[len(strSlice)-1]

	params := url.Values{}
	params.Add("access_key", apiKey)
	params.Add("languages", "en")

	switch endpoint {
	case "news":
		params.Add("date", "2025-07-01,2025-07-31")
	case "sources":
		params.Add("search", "abc")
	}

	baseURL.RawQuery = params.Encode()

	return baseURL.String(), nil
}
