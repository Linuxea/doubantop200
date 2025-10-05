package douban

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

const (
	baseURL          = "https://movie.douban.com/top250"
	pageSize         = 25
	defaultDelay     = 2 * time.Second
	defaultDetailGap = 500 * time.Millisecond
	userAgent        = "Mozilla/5.0 (compatible; DoubanTop250Bot/2.0; +https://github.com/linuxea/doubantop200)"
	maxTotalItems    = 250
)

// Movie represents a Douban Top250 movie with extended metadata.
type Movie struct {
	Rank          int      `json:"rank"`
	Title         string   `json:"title"`
	OriginalTitle string   `json:"original_title,omitempty"`
	Year          string   `json:"year,omitempty"`
	Regions       []string `json:"regions,omitempty"`
	Genres        []string `json:"genres,omitempty"`
	Rating        float64  `json:"rating,omitempty"`
	Votes         int      `json:"votes,omitempty"`
	Quote         string   `json:"quote,omitempty"`
	DetailURL     string   `json:"detail_url,omitempty"`
	Directors     []string `json:"directors,omitempty"`
	Cast          []string `json:"cast,omitempty"`
	Summary       string   `json:"summary,omitempty"`
}

// Config controls the crawler behaviour.
type Config struct {
	// HTTPClient allows using a custom HTTP client. If nil, http.DefaultClient is used.
	HTTPClient *http.Client
	// Delay is the interval to wait between page requests.
	Delay time.Duration
	// DetailDelay is the interval between detail page requests.
	DetailDelay time.Duration
	// BaseURL allows overriding the default Top250 endpoint. Primarily for tests.
	BaseURL string
	// SkipDetails disables fetching movie detail pages when true.
	SkipDetails bool
}

// Client fetches movie data from Douban.
type Client struct {
	cfg Config
}

// NewClient returns a Client with sensible defaults for polite crawling.
func NewClient(cfg Config) *Client {
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: 12 * time.Second}
	}
	if cfg.Delay < 0 {
		cfg.Delay = 0
	}
	if cfg.Delay == 0 {
		cfg.Delay = defaultDelay
	}
	if cfg.DetailDelay < 0 {
		cfg.DetailDelay = 0
	}
	if cfg.DetailDelay == 0 && !cfg.SkipDetails {
		cfg.DetailDelay = defaultDetailGap
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = baseURL
	}
	return &Client{cfg: cfg}
}

// FetchTop250 retrieves the movie metadata of Douban's Top 250 list.
func (c *Client) FetchTop250() ([]Movie, error) {
	var movies []Movie
	for start := 0; start < maxTotalItems; start += pageSize {
		pageMovies, err := c.fetchPage(start)
		if err != nil {
			return nil, fmt.Errorf("fetch page %d: %w", start, err)
		}
		for i := range pageMovies {
			if !c.cfg.SkipDetails && pageMovies[i].DetailURL != "" {
				if err := c.populateDetail(&pageMovies[i]); err != nil {
					return nil, fmt.Errorf("fetch detail for %s: %w", pageMovies[i].Title, err)
				}
				if c.cfg.DetailDelay > 0 {
					time.Sleep(c.cfg.DetailDelay)
				}
			}
			movies = append(movies, pageMovies[i])
		}
		if len(pageMovies) < pageSize {
			break
		}
		if c.cfg.Delay > 0 {
			time.Sleep(c.cfg.Delay)
		}
	}
	return movies, nil
}

func (c *Client) fetchPage(start int) ([]Movie, error) {
	u, err := url.Parse(c.cfg.BaseURL)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("start", fmt.Sprintf("%d", start))
	u.RawQuery = q.Encode()

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.cfg.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %s", resp.Status)
	}

	return parseListPage(resp.Body)
}

func (c *Client) populateDetail(movie *Movie) error {
	req, err := http.NewRequest(http.MethodGet, movie.DetailURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.cfg.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %s", resp.Status)
	}

	detail, err := parseDetailPage(resp.Body)
	if err != nil {
		return err
	}

	if detail.Summary != "" {
		movie.Summary = detail.Summary
	}
	if len(detail.Directors) > 0 {
		movie.Directors = detail.Directors
	}
	if len(detail.Cast) > 0 {
		movie.Cast = detail.Cast
	}
	if len(detail.Genres) > 0 {
		movie.Genres = detail.Genres
	}
	if len(detail.Regions) > 0 {
		movie.Regions = detail.Regions
	}
	if detail.Year != "" {
		movie.Year = detail.Year
	}
	return nil
}

var (
	digitsRegexp   = regexp.MustCompile(`\d+`)
	yearInfoRegexp = regexp.MustCompile(`\d{4}[^/]*\s*/`)
)

func parseListPage(r io.Reader) ([]Movie, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, err
	}

	items := doc.Find(".grid_view .item")
	if items.Length() == 0 {
		return nil, errors.New("no movies found in page")
	}

	var movies []Movie
	items.Each(func(_ int, s *goquery.Selection) {
		rankText := normalizeSpaces(s.Find(".pic em").First().Text())
		rank, _ := strconv.Atoi(rankText)

		hd := s.Find(".info .hd")
		link, _ := hd.Find("a").Attr("href")
		title := normalizeSpaces(hd.Find(".title").First().Text())
		originalTitle := normalizeSpaces(hd.Find(".title").Eq(1).Text())
		if originalTitle == "" {
			other := normalizeSpaces(hd.Find(".other").Text())
			originalTitle = strings.Trim(other, "/ ")
		}
		originalTitle = strings.Trim(originalTitle, "/ ")

		star := s.Find(".info .star")
		ratingText := normalizeSpaces(star.Find(".rating_num").Text())
		rating, _ := strconv.ParseFloat(ratingText, 64)

		votes := 0
		star.Find("span").Each(func(_ int, span *goquery.Selection) {
			text := normalizeSpaces(span.Text())
			if strings.HasSuffix(text, "人评价") {
				votes = parseDigits(text)
			}
		})

		quote := normalizeSpaces(s.Find(".info .quote .inq").Text())

		desc := normalizeSpaces(s.Find(".info .bd p").First().Text())
		directors, cast := parsePeople(desc)

		metaText := normalizeMeta(s.Find(".info .bd p").Eq(1).Text())
		year, regions, genres := parseMeta(metaText)

		movies = append(movies, Movie{
			Rank:          rank,
			Title:         title,
			OriginalTitle: originalTitle,
			Year:          year,
			Regions:       regions,
			Genres:        genres,
			Rating:        rating,
			Votes:         votes,
			Quote:         quote,
			DetailURL:     link,
			Directors:     directors,
			Cast:          cast,
		})
	})

	return movies, nil
}

type movieDetail struct {
	Summary   string
	Directors []string
	Cast      []string
	Genres    []string
	Regions   []string
	Year      string
}

func parseDetailPage(r io.Reader) (movieDetail, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return movieDetail{}, err
	}

	info := doc.Find("#info")
	result := movieDetail{}

	summarySel := doc.Find("#link-report span[property='v:summary'], #link-report-intra span[property='v:summary']")
	var summary string
	summarySel.Each(func(_ int, sel *goquery.Selection) {
		text := normalizeSpaces(sel.Text())
		if text != "" && len(text) > len(summary) {
			summary = text
		}
	})
	if summary == "" {
		summary = normalizeSpaces(doc.Find("#link-report").Text())
	}
	if summary != "" {
		result.Summary = summary
	}

	doc.Find("#info a[rel='v:directedBy']").Each(func(_ int, sel *goquery.Selection) {
		if name := normalizeSpaces(sel.Text()); name != "" {
			result.Directors = appendUnique(result.Directors, name)
		}
	})

	doc.Find("#info a[rel='v:starring']").Each(func(_ int, sel *goquery.Selection) {
		if name := normalizeSpaces(sel.Text()); name != "" {
			result.Cast = appendUnique(result.Cast, name)
		}
	})

	doc.Find("#info span[property='v:genre']").Each(func(_ int, sel *goquery.Selection) {
		if genre := normalizeSpaces(sel.Text()); genre != "" {
			result.Genres = appendUnique(result.Genres, genre)
		}
	})

	if year := normalizeSpaces(doc.Find("#content span.year").First().Text()); year != "" {
		result.Year = strings.Trim(year, "() ")
	}

	infoMap := buildInfoMap(info)
	if result.Year == "" {
		if release := infoMap["上映日期"]; release != "" {
			parts := strings.Split(release, " / ")
			if len(parts) > 0 {
				result.Year = strings.TrimSpace(parts[0])
			}
		}
	}
	if len(result.Genres) == 0 {
		if genresVal := infoMap["类型"]; genresVal != "" {
			result.Genres = splitAndClean(genresVal)
		}
	}
	if len(result.Regions) == 0 {
		if regionVal := infoMap["制片国家/地区"]; regionVal != "" {
			result.Regions = splitAndClean(regionVal)
		}
	}

	return result, nil
}

func parseDigits(text string) int {
	matches := digitsRegexp.FindAllString(text, -1)
	if len(matches) == 0 {
		return 0
	}
	value, err := strconv.Atoi(strings.Join(matches, ""))
	if err != nil {
		return 0
	}
	return value
}

func parsePeople(desc string) (directors, cast []string) {
	if desc == "" {
		return nil, nil
	}
	desc = strings.ReplaceAll(desc, "\u00a0", " ")
	parts := strings.Split(desc, " 主演:")
	dirPart := trimAfterYearInfo(strings.TrimSpace(strings.TrimPrefix(parts[0], "导演:")))
	if dirPart != "" {
		directors = splitPeople(dirPart)
	}
	if len(parts) > 1 {
		castPart := trimAfterYearInfo(strings.TrimSpace(parts[1]))
		if castPart != "" {
			cast = splitPeople(castPart)
		}
	}
	return directors, cast
}

func trimAfterYearInfo(raw string) string {
	if raw == "" {
		return ""
	}
	if loc := yearInfoRegexp.FindStringIndex(raw); loc != nil {
		return strings.TrimSpace(raw[:loc[0]])
	}
	return strings.TrimSpace(raw)
}

func splitPeople(raw string) []string {
	items := strings.Split(raw, " / ")
	var result []string
	for _, item := range items {
		item = normalizeSpaces(item)
		if item != "" {
			result = append(result, item)
		}
	}
	return result
}

func normalizeSpaces(text string) string {
	text = strings.ReplaceAll(text, "\u00a0", " ")
	text = strings.ReplaceAll(text, "\r", " ")
	text = strings.ReplaceAll(text, "\n", " ")
	return strings.TrimSpace(strings.Join(strings.Fields(text), " "))
}

func normalizeMeta(text string) string {
	return normalizeSpaces(text)
}

func parseMeta(meta string) (year string, regions, genres []string) {
	if meta == "" {
		return
	}
	segments := strings.Split(meta, "/")
	for i := range segments {
		segments[i] = normalizeSpaces(segments[i])
	}
	if len(segments) > 0 {
		year = segments[0]
	}
	if len(segments) > 1 {
		regions = append(regions, strings.Fields(segments[1])...)
	}
	if len(segments) > 2 {
		for _, seg := range segments[2:] {
			genres = append(genres, strings.Fields(seg)...)
		}
	}
	return
}

func appendUnique(list []string, value string) []string {
	for _, existing := range list {
		if existing == value {
			return list
		}
	}
	return append(list, value)
}

func buildInfoMap(info *goquery.Selection) map[string]string {
	result := make(map[string]string)
	raw := strings.ReplaceAll(info.Text(), "\u00a0", " ")
	rawLines := strings.Split(raw, "\n")
	var currentKey string
	for _, line := range rawLines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if idx := strings.Index(line, ":"); idx != -1 {
			key := normalizeSpaces(line[:idx])
			value := normalizeSpaces(line[idx+1:])
			result[key] = value
			currentKey = key
		} else if currentKey != "" {
			result[currentKey] = strings.TrimSpace(result[currentKey] + " " + line)
		}
	}
	return result
}

func splitAndClean(value string) []string {
	value = strings.ReplaceAll(value, "\u00a0", " ")
	parts := strings.Split(value, " / ")
	var result []string
	for _, part := range parts {
		for _, token := range strings.Fields(part) {
			if token != "" {
				result = append(result, token)
			}
		}
	}
	return result
}
