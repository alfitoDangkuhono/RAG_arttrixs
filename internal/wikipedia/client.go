package wikipedia

import (
	"AI/config"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// package ini di gunakan untuk integrasi ke source information yang nantinya akan di embed kemudian di berikan ke AI service
type SearchResponse struct {
	Query struct {
		Search []struct {
			Title string `json:"title"`
		} `json:"search"`
	} `json:"query"`
}

type ContentResponse struct {
	Query struct {
		Pages map[string]struct {
			Extract string `json:"extract"`
		} `json:"pages"`
	} `json:"query"`
}

type ClientService struct {
	cfg *config.Config
}

func httpGetWithUserAgent(api string) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodGet, api, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "AI-Wikipedia-Client/1.0 (contact: example@example.com)")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{}
	return client.Do(req)
}

func stripHTMLTags(text string) string {
	// remove HTML tags like <span class="searchmatch">...</span>
	re := regexp.MustCompile(`<[^>]*>`)
	cleanText := re.ReplaceAllString(text, "")
	// decode HTML entities if needed (e.g., &#39; to ')
	cleanText = strings.ReplaceAll(cleanText, "&#39;", "'")
	cleanText = strings.ReplaceAll(cleanText, "&quot;", "\"")
	cleanText = strings.ReplaceAll(cleanText, "&amp;", "&")
	return cleanText
}

func SearchArticle(keyword string) (string, error) {
	api := "https://" + config.LoadConfig().APP_LANGUAGE + ".wikipedia.org/w/api.php?action=query&list=search&format=json&srsearch=" + url.QueryEscape(keyword)

	fmt.Println("api: ", api)
	resp, err := httpGetWithUserAgent(api)

	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("wikipedia search returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result SearchResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("failed to parse wikipedia search response: %w", err)
	}

	if len(result.Query.Search) == 0 {
		return "", fmt.Errorf("article not found")
	}

	return result.Query.Search[0].Title, nil
}

func GetArticle(title string) (string, error) {
	api := "https://" + config.LoadConfig().APP_LANGUAGE + ".wikipedia.org/w/api.php?action=query&prop=extracts&explaintext&format=json&titles=" + url.QueryEscape(title)
	resp, err := httpGetWithUserAgent(api)

	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("wikipedia page returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result ContentResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("failed to parse wikipedia page response: %w", err)
	}

	for _, page := range result.Query.Pages {
		cleanContent := stripHTMLTags(page.Extract)
		return cleanContent, nil
	}
	return "", fmt.Errorf("content not found")
}
