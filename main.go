package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"golang.org/x/net/html"
)

const sourceURL = "https://tw.sports.yahoo.com/"

type NewsItem struct {
	Rank  int    `json:"rank"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

func extractText(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var sb strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		sb.WriteString(extractText(c))
	}
	return sb.String()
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

	doc, err := html.Parse(strings.NewReader(string(body)))
	if err != nil {
		return nil, err
	}

	seen := map[string]bool{}
	var items []NewsItem

	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "a" {
			var href string
			for _, attr := range n.Attr {
				if attr.Key == "href" {
					href = attr.Val
					break
				}
			}

			if strings.Contains(href, "/news/") {
				title := strings.TrimSpace(extractText(n))
				title = strings.Join(strings.Fields(title), " ")

				if len([]rune(title)) >= 10 && len([]rune(title)) <= 150 && !seen[title] {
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
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if len(items) >= 10 {
				return
			}
			walk(c)
		}
	}
	walk(doc)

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
		fmt.Println("  top-news --json  JSON 格式輸出（agent 模式）")
		fmt.Println("  version          版本資訊")
		return
	}

	switch args[0] {
	case "top-news":
		asJSON := len(args) > 1 && (args[1] == "--json" || args[1] == "--agent")
		cmdTopNews(asJSON)
	case "version":
		fmt.Println("tw-sports v1.0.1")
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", args[0])
		os.Exit(2)
	}
}
