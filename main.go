package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
)

const sourceURL = "https://tw.sports.yahoo.com/"

type NewsItem struct {
	Rank  int    `json:"rank"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

func fetchNews() ([]NewsItem, error) {
	req, _ := http.NewRequest("GET", sourceURL, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")
	req.Header.Set("Accept-Language", "zh-TW,zh;q=0.9")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	re := regexp.MustCompile(`<a[^>]+href="([^"]*(?:sports\.yahoo\.com|/news/)[^"]*)"[^>]*>([^<]{10,150})</a>`)
	matches := re.FindAllSubmatch(body, -1)

	seen := map[string]bool{}
	var items []NewsItem

	for _, m := range matches {
		href := string(m[1])
		title := strings.TrimSpace(string(m[2]))

		if seen[title] || !strings.Contains(href, "/news/") {
			continue
		}
		seen[title] = true

		url := href
		if !strings.HasPrefix(url, "http") {
			url = "https://tw.sports.yahoo.com" + url
		}

		items = append(items, NewsItem{
			Rank:  len(items) + 1,
			Title: title,
			URL:   url,
		})

		if len(items) >= 10 {
			break
		}
	}

	return items, nil
}

func cmdTopNews(asJSON bool) {
	items, err := fetchNews()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(5)
	}

	if asJSON {
		json.NewEncoder(os.Stdout).Encode(map[string]any{
			"ok":    true,
			"count": len(items),
			"news":  items,
		})
		return
	}

	for _, item := range items {
		fmt.Printf("%d. %s\n   %s\n\n", item.Rank, item.Title, item.URL)
	}
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		fmt.Println("tw-sports — 台灣 Yahoo 體育新聞")
		fmt.Println()
		fmt.Println("Commands:")
		fmt.Println("  top-news         今日前 10 條體育新聞")
		fmt.Println("  top-news --json  JSON 格式輸出")
		fmt.Println("  version          版本資訊")
		return
	}

	switch args[0] {
	case "top-news":
		asJSON := len(args) > 1 && (args[1] == "--json" || args[1] == "--agent")
		cmdTopNews(asJSON)

	case "version":
		fmt.Println("tw-sports v1.0.0")

	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", args[0])
		os.Exit(2)
	}
}
