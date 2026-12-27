package main

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	specsPath = "data/apple-specs.json"
	// specsPause keeps the check gentle: about 250 pages in five minutes.
	specsPause = time.Second
)

type specsTable struct {
	Pages map[string][]string `json:"pages"`
}

var (
	heading    = regexp.MustCompile(`(?s)<h1[^>]*>(.*?)</h1>`)
	tag        = regexp.MustCompile(`<[^>]*>`)
	specsTitle = regexp.MustCompile(`(?i)^(.*) - tech(?:nical)? specs?(?:ifications?)?$`)
)

// checkSpecs asks Apple for every page and lists those that no longer answer
// or whose title no longer names the devices that link to them.
func checkSpecs(ctx context.Context, client *http.Client, base string, pause time.Duration, out io.Writer) error {
	var devices table
	if err := readJSON(tablePath, &devices); err != nil {
		return err
	}
	var specs specsTable
	if err := readJSON(specsPath, &specs); err != nil {
		return err
	}
	wrong := 0
	for i, number := range slices.Sorted(maps.Keys(specs.Pages)) {
		if i > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(pause):
			}
		}
		title, err := pageTitle(ctx, client, base+number)
		if err != nil {
			wrong++
			_, _ = fmt.Fprintf(out, "%s: %v\n", number, err)
			continue
		}
		for _, identifier := range specs.Pages[number] {
			if name := devices.Devices[identifier]; !specsName(title, name) {
				wrong++
				_, _ = fmt.Fprintf(out, "%s: %q does not name %s, %s\n", number, title, identifier, name)
			}
		}
	}
	_, _ = fmt.Fprintf(out, "%d pages checked, %d wrong\n", len(specs.Pages), wrong)
	if wrong > 0 {
		return errors.New("some addresses are no longer right")
	}
	return nil
}

func pageTitle(ctx context.Context, client *http.Client, address string) (string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return "", err
	}
	request.Header.Set("Accept-Language", "en-US")
	request.Header.Set("User-Agent", "go-platform-names check-specs")
	response, err := client.Do(request)
	if err != nil {
		return "", err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("answered %s", response.Status)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 4<<20))
	if err != nil {
		return "", err
	}
	found := heading.FindSubmatch(body)
	if found == nil {
		return "", errors.New("has no heading")
	}
	return strings.Join(strings.Fields(html.UnescapeString(tag.ReplaceAllString(string(found[1]), ""))), " "), nil
}

// specsName reports whether the title is that of the specifications of the
// named device. Of a name with several products, each has to be on the page.
func specsName(title, name string) bool {
	parts := specsTitle.FindStringSubmatch(title)
	if parts == nil {
		return false
	}
	listed := titleProducts(parts[1])
	for _, product := range strings.Split(plain(name), " or ") {
		own := specsWords(product)
		if !slices.ContainsFunc(listed, func(theirs []string) bool { return sameProduct(theirs, own) }) {
			return false
		}
	}
	return true
}

var (
	// Two titles in one: "MacBook Pro (15-inch, Mid 2009) and (15-inch, 2.53 GHz, Mid 2009)".
	twoTitles = regexp.MustCompile(`^(.*?)(\([^)]*\)) and (\([^)]*\))$`)
	// What a title lists between commas: "M5 Pro or M5 Max", "Early 2008 and Late 2008".
	listing = regexp.MustCompile(`([^(,]*?) (?:or|and) ([^),]*)`)
	// What names say and titles mostly leave out, removed from both: a connection, a region, a size of case or
	// storage, a processor, a graphics chip, a revision, a first generation, "with Retina display".
	detail = regexp.MustCompile(`wi-fi \(mid 2012\)|wi-fi|\+ (?:cellular|3g|ethernet)|\((?:1 / 2 tb|1tb|gsm|cdma|vz|mm|td-lte|us|global|china mainland|gsm, 2012)\)|` +
		`\bgps\b|\b[0-9]{2}mm|(?:integrated|dedicated) graphics|radeon pro 5600m graphics|rx 5700/xt|core (?:i5/i7|i5|i7|2 duo)|\b[0-9]+-core|rev a\b|1st generation|with retina display`)
	suffix = regexp.MustCompile(`\b([am][0-9]+) (pro|max|ultra)\b`)
	chip   = regexp.MustCompile(`^[am][0-9]+(?:pro|max|ultra)?$`)
	inches = regexp.MustCompile(`^[0-9.]+inch$`)
	year   = regexp.MustCompile(`^20[0-9]{2}$`)
)

func plain(text string) string {
	text = strings.NewReplacer("\u2011", "-", "\u2013", "-", "\u00a0", " ").Replace(text)
	return strings.ReplaceAll(strings.ToLower(text), "1 or 2 tb", "1 / 2 tb")
}

func titleProducts(title string) [][]string {
	title = plain(title)
	if two := twoTitles.FindStringSubmatch(title); two != nil {
		return [][]string{specsWords(two[1] + two[2]), specsWords(two[1] + two[3])}
	}
	if list := listing.FindStringSubmatchIndex(title); list != nil {
		before, after := title[:list[0]], title[list[1]:]
		return [][]string{
			specsWords(before + title[list[2]:list[3]] + after),
			specsWords(before + title[list[4]:list[5]] + after),
		}
	}
	return [][]string{specsWords(title)}
}

// specsWords gives the words of a product without its details, a chip and its
// suffix as one word.
func specsWords(product string) []string {
	product = suffix.ReplaceAllString(detail.ReplaceAllString(product, " "), "$1$2")
	return word.FindAllString(strings.ReplaceAll(product, "-inch", "inch"), -1)
}

// sameProduct compares a title's product with ours. Every word has to be in
// both, but for the few that Apple's titles leave out.
func sameProduct(theirs, ours []string) bool {
	has := func(words []string, kind *regexp.Regexp) bool { return slices.ContainsFunc(words, kind.MatchString) }
	title := func(words ...string) bool {
		return !slices.ContainsFunc(words, func(w string) bool { return !slices.Contains(theirs, w) })
	}
	for _, w := range theirs {
		// Our names of the first Mac Studios lack the year.
		first := w == "2022" && title("mac", "studio") && (slices.Contains(ours, "m1max") || slices.Contains(ours, "m1ultra"))
		if !slices.Contains(ours, w) && !first {
			return false
		}
	}
	for _, w := range ours {
		switch {
		case slices.Contains(theirs, w):
		case chip.MatchString(w) && !has(theirs, chip) && has(theirs, year): // Mac mini (2024)
		case inches.MatchString(w) && !has(theirs, inches) && has(theirs, year): // iMac (Early 2006)
		case (w == "late" || w == "mid") && has(theirs, year): // Mac mini (2018)
		case w == "nov" && title("2024"): // of 2023 there are two models, and only the later says Nov
		case w == "rack" && title("mac", "pro", "2023"): // one page for both
		case (w == "two" || w == "four" || w == "ports") && title("imac", "m1"): // iMac (24-inch, M1, 2021)
		case (w == "retina" || w == "5k") && title("imac", "pro"): // iMac Pro (2017)
		case (w == "4th" || w == "generation") && title("tv", "hd"): // Apple TV HD
		default:
			return false
		}
	}
	return true
}
