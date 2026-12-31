package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"html"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

type Story struct {
	Alternative                              string
	Source                                   string
	Title, Link, Image, Duration, Kind, Date string
	PlayDate                                 string
	Tags                                     []string
}
type Magazine struct {
	Items []Story
	At    time.Time
	Stale bool
}
type article struct{ Title, Permalink, FeaturedImage, VideoDuration, Date string }

var official = regexp.MustCompile(`^https://www\.nba\.com/(news|watch/video)/[a-zA-Z0-9_-]+/?$`)

func addArticle(items *[]Story, raw json.RawMessage) {
	var v article
	if json.Unmarshal(raw, &v) != nil || v.Title == "" {
		return
	}
	link, _, _ := strings.Cut(v.Permalink, "?")
	if !official.MatchString(link) {
		return
	}
	for _, item := range *items {
		if item.Link == link {
			return
		}
	}
	kind := "资讯"
	if strings.Contains(link, "/watch/video/") {
		kind = "高光"
		if strings.Contains(link, "/top-10-") || strings.HasPrefix(strings.ToLower(v.Title), "top 10 ") {
			kind = "十佳球"
		} else if strings.Contains(link, "recap") {
			kind = "集锦"
		}
	}
	if !strings.HasPrefix(v.FeaturedImage, "https://cdn.nba.com/") {
		v.FeaturedImage = ""
	}
	item := Story{Title: html.UnescapeString(v.Title), Link: link, Image: v.FeaturedImage, Duration: v.VideoDuration, Kind: kind, Date: v.Date}
	if kind == "十佳球" {
		var metadata struct {
			Taxonomy struct{ Tags map[string]string }
		}
		if json.Unmarshal(raw, &metadata) == nil {
			for _, name := range metadata.Taxonomy.Tags {
				item.Tags = append(item.Tags, name)
			}
			sort.Strings(item.Tags)
		}
		// The publish timestamp can be a day later than the games in the edition.
		if date, err := time.Parse("January 2, 2006", strings.TrimPrefix(v.Title, "Top 10 Plays - ")); err == nil {
			item.PlayDate = date.Format(time.DateOnly)
		}
	}
	*items = append(*items, item)
}

func parseMagazine(page []byte) (Magazine, error) {
	var out Magazine
	_, body, _ := bytes.Cut(page, []byte(`id="__NEXT_DATA__"`))
	_, body, _ = bytes.Cut(body, []byte(">"))
	body, _, _ = bytes.Cut(body, []byte("</script>"))
	var doc struct {
		Props struct {
			PageProps struct {
				Home struct {
					Carousel, Headlines struct{ Items []json.RawMessage }
					MainFeed            []struct{ Value json.RawMessage }
				}
			}
		}
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return out, err
	}
	h := doc.Props.PageProps.Home
	for _, section := range h.MainFeed {
		var list struct{ Content []json.RawMessage }
		if json.Unmarshal(section.Value, &list) == nil {
			for _, raw := range list.Content {
				addArticle(&out.Items, raw)
			}
		}
	}
	for _, raw := range append(h.Headlines.Items, h.Carousel.Items...) {
		addArticle(&out.Items, raw)
	}
	if len(out.Items) == 0 {
		return out, errors.New("no published stories")
	}
	sort.SliceStable(out.Items, func(i, j int) bool { return out.Items[i].Date > out.Items[j].Date })
	out.At = time.Now().UTC()
	return out, nil
}
func nbaMagazine() (Magazine, error) {
	req, err := http.NewRequest("GET", "https://www.nba.com/", nil)
	if err != nil {
		return Magazine{}, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")
	res, err := nbaClient.Do(req)
	if err != nil {
		return Magazine{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return Magazine{}, errors.New("NBA unavailable")
	}
	page, err := io.ReadAll(io.LimitReader(res.Body, 6<<20))
	if err != nil {
		return Magazine{}, err
	}
	return parseMagazine(page)
}

var newsCache struct {
	sync.Mutex
	last Magazine
}

func (a *App) Magazine() (Magazine, error) {
	newsCache.Lock()
	defer newsCache.Unlock()
	last := newsCache.last
	if len(last.Items) == 0 {
		_ = json.Unmarshal(a.savedStory("index-official"), &last)
	}
	if time.Since(last.At) < 110*time.Second {
		return last, nil
	}
	next, err := fetchMagazine()
	if err != nil {
		if len(last.Items) == 0 {
			return Magazine{}, err
		}
		last.Stale = true
		return last, nil
	}
	if raw, e := json.Marshal(next); e == nil {
		a.cacheStory("index-official", raw)
	}
	newsCache.last = next
	return next, nil
}

// Resolve only NBA's dated editorial artwork. Bound concurrency separately from scores.
var artworkPath = regexp.MustCompile(`^/artwork/([0-9]{4}/[0-9]{2}/[A-Za-z0-9_.-]+\.(?:jpg|jpeg|png|webp))$`)
var artworkSlots = make(chan struct{}, 4)

func (a *App) artwork(w http.ResponseWriter, r *http.Request) {
	m := artworkPath.FindStringSubmatch(r.URL.Path)
	if r.Method != "GET" || m == nil {
		http.NotFound(w, r)
		return
	}
	select {
	case artworkSlots <- struct{}{}:
		defer func() { <-artworkSlots }()
	case <-r.Context().Done():
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), "GET", "https://cdn.nba.com/manage/"+m[1], nil)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")
	res, err := nbaClient.Do(req)
	if err != nil {
		http.Error(w, "artwork unavailable", 502)
		return
	}
	defer res.Body.Close()
	const limit = 5 << 20
	b, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	kind := http.DetectContentType(b)
	if res.StatusCode != 200 || err != nil || len(b) > limit || (kind != "image/jpeg" && kind != "image/png" && kind != "image/webp") {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "private, max-age=43200")
	w.Header().Set("Content-Type", kind)
	w.Write(b)
}
