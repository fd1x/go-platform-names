package main

import (
	"bytes"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRead(t *testing.T) {
	files := fstest.MapFS{
		"iPhone/a.json":  {Data: []byte(`{"name":"iPhone 16 Pro","type":"iPhone","identifier":"iPhone17,1","released":"2024-09-20"}`)},
		"Mac/late.json":  {Data: []byte(`{"name":"MacBook Air (2017)","type":"MacBook Air","identifier":"MacBookAir7,2","released":"2017-06-07"}`)},
		"Mac/early.json": {Data: []byte(`{"name":"MacBook Air (2015)","type":"MacBook Air","identifier":["MacBookAir7,2"],"released":["2015-03-09"]}`)},
		"Mac/x.json":     {Data: []byte(`{"name":"Next Mac","type":"Mac mini","identifier":"Mac15,1","released":"2099-01-01"}`)},
		"Mac/y.json":     {Data: []byte(`{"name":"Prototype","type":"Mac mini","identifier":"Mac15,2","internal":true}`)},
		"iBridge/t.json": {Data: []byte(`{"name":"T1","type":"iBridge","identifier":"Watch2,5","released":"2016-11-12"}`)},
		"Mac/z.json":     {Data: []byte(`{"name":"Undated Mac","type":"Mac mini","identifier":"Mac15,3"}`)},
		"Other/o.json":   {Data: []byte(`{"name":"HomePod","type":"HomePod","identifier":"AudioAccessory1,1","released":"2018-02-09"}`)},
		"Other/n.json":   {Data: []byte(`{"name":"A case","type":"Cases"}`)},
	}
	devices, skipped, err := read(files, "2026-01-01")
	require.NoError(t, err)
	assert.Equal(t, map[string]string{
		"iPhone17,1":    "iPhone 16 Pro",
		"MacBookAir7,2": "MacBook Air (2015) or MacBook Air (2017)",
	}, devices)
	assert.Equal(t, []string{"AudioAccessory"}, skipped)
}

func TestReadRefusesAnEmptyCheckout(t *testing.T) {
	_, _, err := read(fstest.MapFS{}, "2026-01-01")
	require.Error(t, err)
}

func TestCorrect(t *testing.T) {
	fixes := corrections{
		"Mac1,1": {AppleDB: "Wrong"},
		"Mac1,2": {AppleDB: "Gone since"},
		"Mac1,3": {Name: "Ours"},
		"Mac1,4": {AppleDB: "Theirs", Name: "Ours"},
	}
	devices := map[string]string{"Mac1,1": "Wrong", "Mac1,3": "New at theirs", "Mac1,4": "Theirs"}
	notes := correct(devices, fixes)
	assert.Equal(t, map[string]string{"Mac1,3": "Ours", "Mac1,4": "Ours"}, devices)
	require.Len(t, notes, 2)
	assert.Contains(t, notes[0], "Mac1,2")
	assert.Contains(t, notes[1], "Mac1,3")
}

func TestEveryCorrectionIsInTheTable(t *testing.T) {
	t.Chdir("../..")
	var fixes corrections
	require.NoError(t, readJSON(correctionsPath, &fixes))
	var current table
	require.NoError(t, readJSON(tablePath, &current))
	for id, fix := range fixes {
		assert.Equal(t, fix.Name, current.Devices[id], id)
		assert.NotEmpty(t, fix.Source, id)
	}
	assert.Len(t, current.Source.Commit, 40)
	assert.Equal(t, "MIT", current.Source.License)
}

func TestCompare(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, compare(strings.NewReader("iPhone17,1|iPhone 16 Pro\niPhone17,2|iPhone 16 Pro\nMacFamily20,1|Mac\n"), &out))
	assert.Contains(t, out.String(), "iPhone17,2")
	assert.Contains(t, out.String(), "2 compared, 1 differ")
	require.Error(t, compare(strings.NewReader(""), &out))
}

func TestSameModel(t *testing.T) {
	assert.True(t, sameModel("iPad Pro 11-inch (1st generation) Wi-Fi", "iPad Pro (11-inch)"))
	assert.True(t, sameModel("Apple TV (3rd generation)", "AppleTV"))
	assert.False(t, sameModel("iPhone 16 Pro Max", "iPhone 16 Pro"))
	assert.False(t, sameModel("iPhone 16", "iPhone 16 Pro"))
	assert.False(t, sameModel("iPad Air 2 Wi-Fi", "iPad Air"))
	assert.False(t, sameModel("Apple Watch Ultra 2", "Apple Watch Ultra"))
	assert.False(t, sameModel("iPhone 15 Pro", "iPhone 16 Pro"))
}
