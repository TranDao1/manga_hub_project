package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

// --- Configuration ---
const (
	baseURL      = "https://api.mangadex.org"
	limitPerCat  = 20
	outputFile   = "../../data/manga_full_data.json"
	requestDelay = 1000 * time.Millisecond // Increase from 250ms to 1s
)

// --- Structs (Matching your project) ---

type MangaFullData struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Author      string    `json:"author"`
	Genres      []string  `json:"genres"`
	Status      string    `json:"status"`
	Description string    `json:"description"`
	CoverURL    string    `json:"cover_url"`
	SourceURL   string    `json:"source_url,omitempty"`
	Chapters    []Chapter `json:"chapters"`
}

type Chapter struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	URL       string   `json:"url"`
	ImageURLs []string `json:"images"`
}

// --- MangaDex API Structs ---

type MDResponse struct {
	Data []MDManga `json:"data"`
}

type MDManga struct {
	ID            string           `json:"id"`
	Attributes    MDAttributes     `json:"attributes"`
	Relationships []MDRelationship `json:"relationships"`
}

type MDAttributes struct {
	Title           map[string]string `json:"title"`
	Description     map[string]string `json:"description"`
	Status          string            `json:"status"`
	Tags            []MDTag           `json:"tags"`
	PublicationDemo string            `json:"publicationDemographic"` // shoujo, shounen, etc
}

type MDTag struct {
	Attributes struct {
		Name map[string]string `json:"name"`
	} `json:"attributes"`
}

type MDRelationship struct {
	Type       string                   `json:"type"`
	Attributes MDRelationshipAttributes `json:"attributes"` // Populate via includes
}
type MDRelationshipAttributes struct {
	FileName string `json:"fileName"` // For cover_art
	Name     string `json:"name"`     // For author
}

type MDChapterResponse struct {
	Data []MDChapter `json:"data"`
}

type MDChapter struct {
	ID         string              `json:"id"`
	Attributes MDChapterAttributes `json:"attributes"`
}

type MDChapterAttributes struct {
	Title   string `json:"title"`
	Chapter string `json:"chapter"`
}

type MDAtHomeResponse struct {
	BaseURL string    `json:"baseUrl"`
	Chapter MDHomeChp `json:"chapter"`
}
type MDHomeChp struct {
	Hash string   `json:"hash"`
	Data []string `json:"data"` // filenames
}

func main() {
	maxManga := flag.Int("max-manga", 0, "maximum number of new manga to process (0 means unlimited)")
	flag.Parse()
	if *maxManga < 0 {
		log.Fatal("-max-manga cannot be negative")
	}

	client := &http.Client{Timeout: 30 * time.Second}

	// 1. Categories to fetch
	demographics := []string{}
	genres := []string{"action", "comedy", "fantasy", "adventure", "drama", "slice-of-life"}

	// 2. Load existing data
	existingData, existingIDs := loadExistingData()
	fmt.Printf("Loaded %d existing manga.\n", len(existingData))

	var newManga []MangaFullData

	// 3. Fetch Demographics
	for _, demo := range demographics {
		if limitReached(*maxManga, len(newManga)) {
			break
		}

		fmt.Printf(">>> Fetching Demographic: %s\n", demo)
		results := searchManga(client, "publicationDemographic[]", demo)
		mangaDetails := processResults(client, results, existingIDs, remainingLimit(*maxManga, len(newManga)))
		newManga = append(newManga, mangaDetails...)
	}

	// 4. Fetch Genres (Tags)
	// We need to know tag IDs. Since this is a specialized script,
	// I'll assume we search by text or pre-fetched map.
	// For simplicity and reliability, I'll fetch the tag list first if needed,
	// OR use the 'includedTags' param if I had UUIDs.
	// HACK: MangaDex search accepts NO param for generic search, but for genres we need UUIDs.
	// Let's implement a quick Tag Lookup.
	if !limitReached(*maxManga, len(newManga)) {
		tagMap := fetchTags(client)

		for _, genre := range genres {
			if limitReached(*maxManga, len(newManga)) {
				break
			}

			fmt.Printf(">>> Fetching Genre: %s\n", genre)
			tagID, ok := tagMap[genre]
			if !ok {
				fmt.Printf("Warning: Tag %s not found\n", genre)
				continue
			}
			results := searchManga(client, "includedTags[]", tagID)
			mangaDetails := processResults(client, results, existingIDs, remainingLimit(*maxManga, len(newManga)))
			newManga = append(newManga, mangaDetails...)
		}
	}

	// 5. Merge and Save
	// Since `newManga` might duplicate `existingData` (if we fetched something we already had),
	// logic in `processResults` checks `existingIDs`.
	// However, `newManga` itself might have duplicates between categories (an Action Shounen).
	// We handle that before saving.
	finalList := mergeData(existingData, newManga)

	err := saveData(finalList)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("\n✓ SUCCESS. Total Collection Size: %d (Added %d new)\n", len(finalList), len(finalList)-len(existingData))
}

// --- Logic ---

func processResults(client *http.Client, results []MDManga, existingIDs map[string]bool, maxNew int) []MangaFullData {
	var collected []MangaFullData
	for _, md := range results {
		if maxNew > 0 && len(collected) >= maxNew {
			break
		}

		// Dedup check in existing
		if existingIDs[md.ID] {
			continue // Already have this MangaDex ID
		}

		// Also check global unique ID map to prevent duplicates within this run
		// But `existingIDs` is reference passed? No, map is reference.
		// We'll update existingIDs as we go.
		existingIDs[md.ID] = true

		fmt.Printf("   -> Processing: %s\n", getTitle(md))

		m := convertToManga(md)

		// Fetch Chapters (Limit 5 for speed, user asked for images)
		// User said "get chapter images", implying functional reader.
		// Let's get up to 3 chapters to demonstrate without flooding storage.
		chaps := fetchChapters(client, md.ID)
		m.Chapters = chaps

		// If no chapters (or no English ones), maybe skip? No, keep the manga entry.

		collected = append(collected, m)

		// Rate limit
		time.Sleep(requestDelay)
	}
	return collected
}

func limitReached(maxManga, processed int) bool {
	return maxManga > 0 && processed >= maxManga
}

func remainingLimit(maxManga, processed int) int {
	if maxManga == 0 {
		return 0
	}
	return maxManga - processed
}

func searchManga(client *http.Client, key, value string) []MDManga {
	// includes[]=cover_art&includes[]=author
	url := fmt.Sprintf("%s/manga?limit=%d&%s=%s&includes[]=cover_art&includes[]=author&hasAvailableChapters=true", baseURL, limitPerCat, key, value)
	var resp MDResponse
	if err := getJSON(client, url, &resp); err != nil {
		log.Printf("Error searching %s=%s: %v", key, value, err)
		return nil
	}
	return resp.Data
}

func fetchChapters(client *http.Client, mangaID string) []Chapter {
	var allChapters []Chapter
	limit := 100 // MangaDex max limit per request
	offset := 0

	for {
		// Fetch a batch of chapters (using limit & offset)
		// We request English (en), ordered by chapter number descending
		url := fmt.Sprintf("%s/manga/%s/feed?limit=%d&offset=%d&translatedLanguage[]=en&order[chapter]=desc&includes[]=scanlation_group", baseURL, mangaID, limit, offset)

		var resp MDChapterResponse
		if err := getJSON(client, url, &resp); err != nil {
			log.Printf("Error fetching chapters for %s: %v", mangaID, err)
			break
		}

		// If no data returned, we are done
		if len(resp.Data) == 0 {
			break
		}

		// Process this batch
		for _, c := range resp.Data {
			// Fetch images for this chapter
			// imgURLs := fetchChapterImages(client, c.ID)
			var imgURLs []string

			ch := Chapter{
				ID:        c.ID,
				Title:     fmt.Sprintf("Chapter %s", c.Attributes.Chapter),
				URL:       fmt.Sprintf("https://mangadex.org/chapter/%s", c.ID),
				ImageURLs: imgURLs,
			}
			if c.Attributes.Title != "" {
				ch.Title += " - " + c.Attributes.Title
			}

			allChapters = append(allChapters, ch)

			// Respect rate limits! (1 request per chapter image set is heavy)
			time.Sleep(requestDelay)
		}

		// Check if we need to fetch more
		// If we received fewer items than the limit, we reached the end.
		if len(resp.Data) < limit {
			break
		}

		// Prepare offset for next batch
		offset += limit

		// Polite delay between batch requests
		time.Sleep(requestDelay)
	}

	return allChapters
}

func fetchChapterImages(client *http.Client, chapterID string) []string {
	url := fmt.Sprintf("%s/at-home/server/%s", baseURL, chapterID)
	var resp MDAtHomeResponse
	if err := getJSON(client, url, &resp); err != nil {
		log.Printf("Failed at-home for %s: %v", chapterID, err)
		return nil
	}

	// Construct High Quality URLs
	var images []string
	for _, filename := range resp.Chapter.Data {
		// URL Format: https://uploads.mangadex.org/data/{hash}/{filename}
		// resp.BaseURL already has protocol
		fullURL := fmt.Sprintf("%s/data/%s/%s", resp.BaseURL, resp.Chapter.Hash, filename)
		images = append(images, fullURL)
	}
	return images
}

func fetchTags(client *http.Client) map[string]string {
	url := fmt.Sprintf("%s/manga/tag", baseURL)
	var resp struct {
		Data []struct {
			ID         string `json:"id"`
			Attributes struct {
				Name map[string]string `json:"name"`
			} `json:"attributes"`
		} `json:"data"`
	}

	out := make(map[string]string)
	if err := getJSON(client, url, &resp); err != nil {
		return out // Empty
	}

	for _, t := range resp.Data {
		name := strings.ToLower(t.Attributes.Name["en"])
		out[name] = t.ID
		// Fallback for "slice-of-life" vs "slice of life"
		if strings.Contains(name, "slice of life") {
			out["slice-of-life"] = t.ID
		}
	}
	return out
}

// --- Helpers ---

func convertToManga(md MDManga) MangaFullData {
	m := MangaFullData{
		ID:          md.ID, // Use Mangadex ID directly, it's a GUID
		Title:       getTitle(md),
		Description: md.Attributes.Description["en"],
		Status:      md.Attributes.Status,
		SourceURL:   fmt.Sprintf("https://mangadex.org/title/%s", md.ID),
	}

	// Author & Cover
	for _, rel := range md.Relationships {
		if rel.Type == "author" {
			m.Author = rel.Attributes.Name
		}
		if rel.Type == "cover_art" {
			// Cover files are served from MangaDex's uploads host.
			m.CoverURL = fmt.Sprintf("https://uploads.mangadex.org/covers/%s/%s", md.ID, rel.Attributes.FileName)
		}
	}

	// Genres
	for _, t := range md.Attributes.Tags {
		m.Genres = append(m.Genres, t.Attributes.Name["en"])
	}
	if md.Attributes.PublicationDemo != "" {
		m.Genres = append(m.Genres, md.Attributes.PublicationDemo)
	}

	return m
}

func getTitle(md MDManga) string {
	if t, ok := md.Attributes.Title["en"]; ok {
		return t
	}
	// Fallback to any key
	for _, v := range md.Attributes.Title {
		return v
	}
	return "Unknown Title"
}

func getJSON(client *http.Client, url string, target interface{}) error {
	var lastErr error
	for i := 0; i < 3; i++ { // Retry 3 times
		req, _ := http.NewRequest("GET", url, nil)
		req.Header.Set("User-Agent", "MangaHubSeeder/1.0")

		res, err := client.Do(req)
		if err != nil {
			lastErr = err
			time.Sleep(2 * time.Second) // Wait before network retry
			continue
		}

		if res.StatusCode == 200 {
			defer res.Body.Close()
			return json.NewDecoder(res.Body).Decode(target)
		}

		res.Body.Close() // Close body if not 200

		if res.StatusCode == 429 {
			// Rate limited
			fmt.Println("   [Rate Limit] Waiting 5s...")
			time.Sleep(5 * time.Second)
			lastErr = fmt.Errorf("status 429")
			continue
		}

		return fmt.Errorf("status %d", res.StatusCode)
	}
	return lastErr
}

func loadExistingData() ([]MangaFullData, map[string]bool) {
	ids := make(map[string]bool)
	var data []MangaFullData

	if _, err := os.Stat(outputFile); os.IsNotExist(err) {
		return data, ids
	}

	bytes, err := ioutil.ReadFile(outputFile)
	if err != nil {
		return data, ids
	}

	json.Unmarshal(bytes, &data)
	for _, m := range data {
		ids[m.ID] = true
	}
	return data, ids
}

func mergeData(existing []MangaFullData, newItems []MangaFullData) []MangaFullData {
	// Since we filtered by ID during fetch, we can just append.
	// However, duplicates inside `newItems` (same manga in Action and Shounen) need filtering.
	seen := make(map[string]bool)
	var uniqueNew []MangaFullData

	for _, m := range newItems {
		if !seen[m.ID] {
			seen[m.ID] = true
			uniqueNew = append(uniqueNew, m)
		}
	}

	return append(existing, uniqueNew...)
}

func saveData(data []MangaFullData) error {
	file, err := os.Create(outputFile)
	if err != nil {
		return err
	}
	defer file.Close()

	enc := json.NewEncoder(file)
	enc.SetIndent("", "  ")
	return enc.Encode(data)
}
