package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSpecsName(t *testing.T) {
	for _, test := range []struct {
		title, name string
		want        bool
	}{
		{"iPhone 16 Pro - Tech Specs", "iPhone 16 Pro", true},
		{"iPhone X - Technical Specifications", "iPhone X (GSM)", true},
		{"iPad Air 2 - Technical Specification", "iPad Air 2 Wi-Fi", true},
		{"iPad Pro 13\u2011inch (M5) - Tech Specs", "iPad Pro 13-inch Wi-Fi (M5)", true},
		{"iPad mini 2 with Retina display - Technical Specifications", "iPad mini 2 Wi-Fi", true},
		{"Mac mini (M6 or M5 Pro) - Tech Specs", "Mac mini (M6)", true},
		{"Mac mini (2024) - Tech Specs", "Mac mini (M4 Pro, 2024)", true},
		{"MacBook (Early 2008 and Late 2008) - Tech Specs", "MacBook (13-inch, Early 2008) or MacBook (13-inch, Late 2008)", true},

		{"MacBook Pro (15-inch, Mid 2009) and (15-inch, 2.53 GHz, Mid 2009) - Tech Specs", "MacBook Pro (15-inch, Mid 2009, Integrated Graphics)", true},
		{"iMac (Early 2006) - Tech Specs", "iMac (17-inch, Early 2006) or iMac (20-inch, Early 2006)", true},
		{"Mac Studio (2022) - Tech Specs", "Mac Studio (M1 Max)", true},
		{"iPad Pro, 12.9-inch (5th generation) - Technical Specifications", "iPad Pro 12.9-inch (5th generation) Wi-Fi (1 or 2 TB)", true},
		{"iPhone SE - Technical Specifications", "iPhone SE (1st generation)", true},
		{"iPad 2 - Technical Specifications", "iPad 2 Wi-Fi (Mid 2012)", true},
		{"Mac Pro (2023) - Tech Specs", "Mac Pro (2023) or Mac Pro (Rack, 2023)", true},
		{"iMac (24-inch, M1, 2021) - Tech Specs", "iMac (24-inch, M1, 2021, Two Ports)", true},
		{"iMac Pro (2017) - Tech Specs", "iMac Pro (Retina 5K, 27-inch, Late 2017)", true},
		{"Apple TV HD - Tech Specs", "Apple TV HD (4th generation)", true},
		{"Mac mini (2018) - Tech Specs", "Mac mini (Late 2018)", true},
		{"MacBook Pro (14-inch, M4, 2024) - Tech Specs", "MacBook Pro (14-inch, M4, Nov 2024)", true},

		{"MacBook Pro (14-inch, M5 Pro or M5 Max) - Tech Specs", "MacBook Pro 14-inch (M5)", false},
		{"MacBook Pro (14-inch, M5) - Tech Specs", "MacBook Pro (14-inch, M5 Max)", false},
		{"MacBook Pro (14-inch, M5 Pro or M5 Max) - Tech Specs", "MacBook Pro (14-inch PROLED XDR, M5 Max)", false},
		{"MacBook Air (13-inch, 2017) - Technical Specifications", "MacBook Air (13-inch, Early 2015) or MacBook Air (13-inch, 2017)", false},
		{"Mac Studio (2023) - Tech Specs", "Mac Studio (M1 Max)", false},
		{"MacBook Pro (14-inch, 2023) - Tech Specs", "MacBook Pro (14-inch, M3 Pro, Nov 2023)", false},
		{"MacBook Pro (14-inch, 2023) - Tech Specs", "MacBook Pro 14-inch (M5)", false},
		{"iPhone SE - Technical Specifications", "iPhone SE (3rd generation)", false},
		{"Mac Pro - Technical Specifications", "Mac Pro (Mid 2012)", false},
		{"Mac Pro (2019) - Tech Specs", "Mac Pro (2019) or Mac Pro (Rack, 2019)", false},
		{"iMac (24-inch, 2023) - Tech Specs", "iMac (24-inch, M3, 2023, Two Ports)", false},
		{"iMac (27-inch, 2017) - Tech Specs", "iMac (Retina 5K, 27-inch, 2017)", false},
		{"Apple TV 4K - Tech Specs", "Apple TV 4K (4th generation)", false},
		{"Mac mini - Tech Specs", "Mac mini (Late 2018)", false},
		{"Apple Vision Pro - Tech Specs", "Apple Vision Pro (M5)", false},
		{"iPhone - Technical Specifications", "iPhone 3GS", false},
		{"iPhone 16 - Tech Specs", "iPhone 16 Pro", false},
		{"iPhone 16 Pro Max - Tech Specs", "iPhone 16 Pro", false},
		{"iPad Air - Technical Specifications", "iPad Air 2 Wi-Fi", false},
		{"iPad (9th generation) - Technical Specifications", "iPad (8th generation) Wi-Fi", false},
		{"Mac mini (2023) - Tech Specs", "Mac mini (M4, 2024)", false},
		{"MacBook Pro (14-inch, M5 Pro or M5 Max) - Tech Specs", "MacBook Pro (14-inch, M6)", false},
		{"MacBook Pro (16-inch, M5 Pro or M5 Max) - Tech Specs", "MacBook Pro (14-inch, M5 Max)", false},
		{"iPhone 16 Pro", "iPhone 16 Pro", false},
		{"Identify your iPhone model", "iPhone 16 Pro", false},
	} {
		assert.Equal(t, test.want, specsName(test.title, test.name), "%s / %s", test.title, test.name)
	}
}

func TestCheckSpecs(t *testing.T) {
	folder := t.TempDir()
	t.Chdir(folder)
	require.NoError(t, os.Mkdir("data", 0o700))
	require.NoError(t, os.WriteFile(tablePath, []byte(`{"devices":{"iPhone17,1":"iPhone 16 Pro","iPhone17,2":"iPhone 16 Pro Max"}}`), 0o600))
	require.NoError(t, os.WriteFile(specsPath, []byte(`{"pages":{"100001":["iPhone17,1"],"100002":["iPhone17,2"]}}`), 0o600))

	check := func(second string) (string, error) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.URL.Path == "/100001":
				_, _ = w.Write([]byte("<h1 class=\"x\">iPhone&nbsp;16 Pro - <b>Tech</b> Specs\n</h1>"))
			case second != "":
				_, _ = w.Write([]byte("<h1>" + second + "</h1>"))
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		defer server.Close()
		var out bytes.Buffer
		err := checkSpecs(t.Context(), server.Client(), server.URL+"/", 0, &out)
		return out.String(), err
	}

	out, err := check("iPhone 16 Pro Max - Tech Specs")
	require.NoError(t, err)
	assert.Equal(t, "2 pages checked, 0 wrong\n", out)
	for _, second := range []string{"", "iPhone 16 Pro - Tech Specs", "Something else"} {
		out, err = check(second)
		require.Error(t, err)
		assert.Contains(t, out, "100002")
		assert.Contains(t, out, "1 wrong")
	}
}
