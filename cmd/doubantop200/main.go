package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/linuxea/doubantop200/internal/douban"
)

func main() {
	output := flag.String("output", "stdout", "Where to write the titles: stdout or a file path")
	format := flag.String("format", "text", "Output format: text or json")
	interval := flag.Duration("interval", 2*time.Second, "Delay between page fetches to be polite")
	detailInterval := flag.Duration("detail-interval", 500*time.Millisecond, "Delay between detail page requests")
	skipDetail := flag.Bool("skip-detail", false, "Skip fetching detailed pages (faster, less information)")
	maxRetries := flag.Int("max-retries", 3, "Maximum number of retries for transient HTTP errors")
	retryDelay := flag.Duration("retry-delay", 3*time.Second, "Base delay between retry attempts")
	retryJitter := flag.Duration("retry-jitter", 500*time.Millisecond, "Maximum random jitter added to retry delays")
	flag.Parse()

	client := douban.NewClient(douban.Config{
		Delay:       *interval,
		DetailDelay: *detailInterval,
		SkipDetails: *skipDetail,
		MaxRetries:  *maxRetries,
		RetryDelay:  *retryDelay,
		RetryJitter: *retryJitter,
	})
	movies, err := client.FetchTop250()
	if err != nil {
		log.Fatalf("failed to fetch Top250: %v", err)
	}

	var writeErr error
	switch strings.ToLower(*format) {
	case "json":
		writeErr = writeJSON(*output, movies)
	case "text":
		writeErr = writeText(*output, movies)
	default:
		log.Fatalf("unsupported format %q", *format)
	}

	if writeErr != nil {
		log.Fatalf("failed to write output: %v", writeErr)
	}
}

func writeJSON(output string, movies []douban.Movie) error {
	data, err := json.MarshalIndent(movies, "", "  ")
	if err != nil {
		return err
	}
	return writeBytes(output, append(data, '\n'))
}

func writeText(output string, movies []douban.Movie) error {
	var builder strings.Builder
	for _, movie := range movies {
		fmt.Fprintf(&builder, "%d. %s", movie.Rank, movie.Title)
		if movie.Year != "" {
			fmt.Fprintf(&builder, " (%s)", movie.Year)
		}
		builder.WriteByte('\n')
		if movie.OriginalTitle != "" && movie.OriginalTitle != movie.Title {
			fmt.Fprintf(&builder, "   原名: %s\n", movie.OriginalTitle)
		}
		if movie.Rating > 0 {
			fmt.Fprintf(&builder, "   评分: %.1f", movie.Rating)
			if movie.Votes > 0 {
				fmt.Fprintf(&builder, "（%d 人评价）", movie.Votes)
			}
			builder.WriteByte('\n')
		}
		if len(movie.Directors) > 0 {
			fmt.Fprintf(&builder, "   导演: %s\n", strings.Join(movie.Directors, " / "))
		}
		if len(movie.Cast) > 0 {
			fmt.Fprintf(&builder, "   主演: %s\n", strings.Join(movie.Cast, " / "))
		}
		if len(movie.Regions) > 0 {
			fmt.Fprintf(&builder, "   地区: %s\n", strings.Join(movie.Regions, " / "))
		}
		if len(movie.Genres) > 0 {
			fmt.Fprintf(&builder, "   类型: %s\n", strings.Join(movie.Genres, " / "))
		}
		if movie.Quote != "" {
			fmt.Fprintf(&builder, "   短评: %s\n", movie.Quote)
		}
		if movie.Summary != "" {
			fmt.Fprintf(&builder, "   简介: %s\n", movie.Summary)
		}
		if movie.DetailURL != "" {
			fmt.Fprintf(&builder, "   链接: %s\n", movie.DetailURL)
		}
		builder.WriteByte('\n')
	}
	return writeBytes(output, []byte(builder.String()))
}

func writeBytes(output string, data []byte) error {
	if output == "stdout" {
		_, err := os.Stdout.Write(data)
		return err
	}
	return os.WriteFile(output, data, 0o644)
}
