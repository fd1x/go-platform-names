// Command tabledata maintains data/apple.json and checks it and
// data/apple-specs.json. `task refresh`, `task compare-xcode` and
// `task check-specs` run it from the root of the repository.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	platformnames "github.com/fd1x/go-platform-names"
)

const (
	tablePath       = "data/apple.json"
	correctionsPath = "data/apple-corrections.json"
)

type source struct {
	URL     string `json:"url"`
	Commit  string `json:"commit"`
	Date    string `json:"date"`
	License string `json:"license"`
}

type table struct {
	Source  source            `json:"source"`
	Devices map[string]string `json:"devices"`
}

type corrections map[string]correction

// correction says what AppleDB had when it was written, so that the refresh
// can tell when that has changed. An empty Name leaves the identifier out.
type correction struct {
	AppleDB string `json:"appledb"`
	Name    string `json:"name"`
	Source  string `json:"source"`
}

// texts reads AppleDB's fields that hold one string or a list of them.
type texts []string

func (t *texts) UnmarshalJSON(data []byte) error {
	var one string
	if json.Unmarshal(data, &one) == nil {
		*t = texts{one}
		return nil
	}
	return json.Unmarshal(data, (*[]string)(t))
}

type product struct {
	Name       string `json:"name"`
	Type       string `json:"type"`
	Identifier texts  `json:"identifier"`
	Released   texts  `json:"released"`
	Internal   bool   `json:"internal"`
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "tabledata:", err)
		os.Exit(1)
	}
}

func run(args []string, in io.Reader, out io.Writer) error {
	switch {
	case len(args) == 4 && args[0] == "refresh":
		return refresh(args[1], args[2], args[3], out)
	case len(args) == 1 && args[0] == "check-specs":
		return checkSpecs(context.Background(), &http.Client{Timeout: time.Minute}, "https://support.apple.com/", specsPause, out)
	case len(args) == 1 && args[0] == "compare":
		return compare(in, out)
	}
	return errors.New("usage: tabledata refresh <AppleDB checkout> <commit> <date> | tabledata check-specs | tabledata compare < identifier|name lines")
}

func refresh(checkout, commit, date string, out io.Writer) error {
	var fixes corrections
	if err := readJSON(correctionsPath, &fixes); err != nil {
		return err
	}
	var old table
	if err := readJSON(tablePath, &old); err != nil {
		return err
	}
	devices, skipped, err := read(os.DirFS(filepath.Join(checkout, "deviceFiles")), date)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintln(out, "prefixes left out:", strings.Join(skipped, " "))
	for _, note := range correct(devices, fixes) {
		_, _ = fmt.Fprintln(out, note)
	}
	report(old.Devices, devices, out)

	encoded, err := json.MarshalIndent(table{
		Source: source{
			URL:     "https://github.com/littlebyteorg/appledb",
			Commit:  commit,
			Date:    date,
			License: "MIT",
		},
		Devices: devices,
	}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(tablePath, append(encoded, '\n'), 0o600)
}

func readJSON(path string, into any) error {
	data, err := os.ReadFile(path) //nolint:gosec // a constant path
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, into); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// read collects the products released by the date of the types the package
// knows, and the identifier prefixes it does not know.
func read(files fs.FS, date string) (map[string]string, []string, error) {
	products := map[string][]product{}
	skipped := map[string]bool{}
	err := fs.WalkDir(files, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(path) != ".json" {
			return err
		}
		data, err := fs.ReadFile(files, path)
		if err != nil {
			return err
		}
		var p product
		if err := json.Unmarshal(data, &p); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		// AppleDB files the T1 chip of a MacBook Pro under Watch2,5.
		if p.Internal || p.Type == "iBridge" || len(p.Released) == 0 || slices.Min(p.Released) > date {
			return nil
		}
		for _, id := range p.Identifier {
			device, err := platformnames.LookupAppleDevice(id)
			if err != nil {
				continue
			}
			if device.Type == platformnames.TypeUnknown {
				skipped[strings.TrimRight(id, "0123456789,")] = true
				continue
			}
			products[id] = append(products[id], p)
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	if len(products) == 0 {
		return nil, nil, errors.New("no devices found in the checkout")
	}

	devices := make(map[string]string, len(products))
	for id, sharing := range products {
		slices.SortFunc(sharing, func(a, b product) int {
			if c := slices.Compare(a.Released, b.Released); c != 0 {
				return c
			}
			return strings.Compare(a.Name, b.Name)
		})
		var names []string
		for _, p := range sharing {
			if !slices.Contains(names, p.Name) {
				names = append(names, p.Name)
			}
		}
		devices[id] = strings.Join(names, " or ")
	}
	return devices, slices.Sorted(maps.Keys(skipped)), nil
}

// correct applies the corrections and returns a note for each where AppleDB
// has changed since it was written.
func correct(devices map[string]string, fixes corrections) []string {
	var notes []string
	for _, id := range slices.Sorted(maps.Keys(fixes)) {
		fix := fixes[id]
		if devices[id] != fix.AppleDB {
			notes = append(notes, fmt.Sprintf("check the correction of %s: AppleDB had %q and has %q", id, fix.AppleDB, devices[id]))
		}
		if fix.Name == "" {
			delete(devices, id)
		} else {
			devices[id] = fix.Name
		}
	}
	return notes
}

func report(before, after map[string]string, out io.Writer) {
	for _, id := range slices.Sorted(maps.Keys(after)) {
		if name, found := before[id]; !found {
			_, _ = fmt.Fprintf(out, "added   %s: %s\n", id, after[id])
		} else if name != after[id] {
			_, _ = fmt.Fprintf(out, "renamed %s: %s, was %s\n", id, after[id], name)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(before)) {
		if _, found := after[id]; !found {
			_, _ = fmt.Fprintf(out, "removed %s: %s\n", id, before[id])
		}
	}
	_, _ = fmt.Fprintf(out, "%d identifiers\n", len(after))
}

// compare holds the table against lines of identifier|name and lists where the
// other list names a different device. It copies nothing from that list.
func compare(in io.Reader, out io.Writer) error {
	checked, differ := 0, 0
	lines := bufio.NewScanner(in)
	for lines.Scan() {
		id, theirs, found := strings.Cut(lines.Text(), "|")
		if !found {
			return errors.New("expected lines of identifier|name")
		}
		device, err := platformnames.LookupAppleDevice(id)
		if err != nil || device.Type == platformnames.TypeUnknown {
			continue
		}
		checked++
		if !device.Known || !sameModel(device.Name, theirs) {
			differ++
			_, _ = fmt.Fprintf(out, "%s: %q here, %q there\n", id, device.Name, theirs)
		}
	}
	if err := lines.Err(); err != nil {
		return err
	}
	if checked == 0 {
		return errors.New("nothing to compare")
	}
	_, _ = fmt.Fprintf(out, "%d compared, %d differ\n", checked, differ)
	return nil
}

var word = regexp.MustCompile(`[a-z0-9.]+`)

// The words that make another model of the same name.
var modelWords = []string{"air", "max", "mini", "plus", "pro", "se", "ultra"}

var (
	number      = regexp.MustCompile(`^[0-9]+$`)
	parentheses = regexp.MustCompile(`\([^)]*\)`)
)

// sameModel reports whether ours has every word of theirs, and no model word
// or number theirs lacks. In parentheses ours may say more, such as a
// generation, and anywhere a connection.
func sameModel(ours, theirs string) bool {
	a := word.FindAllString(strings.ToLower(ours), -1)
	b := word.FindAllString(strings.ToLower(strings.ReplaceAll(theirs, "AppleTV", "Apple TV")), -1)
	for _, w := range b {
		if !slices.Contains(a, w) {
			return false
		}
	}
	for _, w := range a {
		if slices.Contains(modelWords, w) && !slices.Contains(b, w) {
			return false
		}
	}
	for _, w := range word.FindAllString(parentheses.ReplaceAllString(strings.ToLower(ours), " "), -1) {
		if number.MatchString(w) && !slices.Contains(b, w) {
			return false
		}
	}
	return true
}
