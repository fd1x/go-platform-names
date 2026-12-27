package platformnames

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLookupAppleDeviceKnown(t *testing.T) {
	tests := map[string]struct {
		name string
		kind Type
	}{
		"iPhone1,1":         {"iPhone", TypeIPhone},
		"iPhone14,6":        {"iPhone SE (3rd generation)", TypeIPhone},
		"iPhone17,1":        {"iPhone 16 Pro", TypeIPhone},
		"iPhone18,4":        {"iPhone Air", TypeIPhone},
		"iPad12,1":          {"iPad (9th generation) Wi-Fi", TypeIPad},
		"iPad16,3":          {"iPad Pro 11-inch (M4) Wi-Fi", TypeIPad},
		"iPad16,3-A":        {"iPad Pro 11-inch (M4) Wi-Fi", TypeIPad},
		"iPod9,1":           {"iPod touch (7th generation)", TypeIPodTouch},
		"Mac14,2":           {"MacBook Air (M2, 2022)", TypeMac},
		"Mac18,3":           {"iMac (24-inch, M6, Two ports)", TypeMac},
		"MacBookAir7,2":     {"MacBook Air (13-inch, Early 2015) or MacBook Air (13-inch, 2017)", TypeMac},
		"MacBookPro18,3":    {"MacBook Pro (14-inch, M1 Pro, 2021)", TypeMac},
		"Macmini9,1":        {"Mac mini (M1, Late 2020)", TypeMac},
		"iMacPro1,1":        {"iMac Pro (Retina 5K, 27-inch, Late 2017)", TypeMac},
		"Watch7,5":          {"Apple Watch Ultra 2", TypeAppleWatch},
		"AppleTV11,1":       {"Apple TV 4K (2nd generation)", TypeAppleTV},
		"RealityDevice14,1": {"Apple Vision Pro", TypeAppleVision},
		"arm64":             {"Simulator", TypeSimulator},
		"x86_64":            {"Simulator", TypeSimulator},
	}
	for identifier, want := range tests {
		t.Run(identifier, func(t *testing.T) {
			got, err := LookupAppleDevice(identifier)
			require.NoError(t, err)
			assert.Equal(t, want.name, got.Name)
			assert.Equal(t, want.kind, got.Type)
			assert.Equal(t, identifier, got.Identifier)
			assert.True(t, got.Known)
			assert.Equal(t, want.name, got.String())
		})
	}
}

func TestLookupAppleDeviceUnknown(t *testing.T) {
	tests := map[string]Type{
		"iPhone99,1":  TypeIPhone,
		"iPad12,9":    TypeIPad,
		"Mac18,2":     TypeMac,
		"Mac99,1":     TypeMac,
		"Xserve9,1":   TypeMac,
		"Watch99,1":   TypeAppleWatch,
		"AppleTV14,4": TypeAppleTV,
		"Toaster1,1":  TypeUnknown,
		"iphone17,1":  TypeUnknown,
	}
	for identifier, kind := range tests {
		t.Run(identifier, func(t *testing.T) {
			got, err := LookupAppleDevice(identifier)
			require.NoError(t, err)
			assert.Equal(t, Device{Identifier: identifier, Type: kind}, got)
			assert.Equal(t, identifier, got.String())
		})
	}
}

func TestLookupAppleDeviceMalformed(t *testing.T) {
	for _, identifier := range []string{
		"", " ", "iPhone", "iPhone17", "iPhone17,", "iPhone,1", "17,1", "iPhone17.1",
		" iPhone17,1", "iPhone17,1 ", "iPhone17,1\n", "iPhone17,1\x00", "iPhone17,1,1",
		"iPhone17,1-", "iPhone17,1-AB", "iPhone17,1-C", "iPhone1234,1", "iPhone-17,1", "iPhone１7,1",
		"<script>1,1", "arm64e", "ARM64", strings.Repeat("a", 17) + "1,1",
		strings.Repeat("iPhone17,1", 100_000),
	} {
		got, err := LookupAppleDevice(identifier)
		require.ErrorIs(t, err, ErrMalformed, "%.40q", identifier)
		assert.Zero(t, got)
	}
}

func TestAppleTable(t *testing.T) {
	require.Greater(t, len(appleNames()), 400)
	for identifier, name := range appleNames() {
		assert.NotContains(t, identifier, "-")
		got, err := LookupAppleDevice(identifier)
		require.NoError(t, err, identifier)
		assert.NotEqual(t, TypeUnknown, got.Type, identifier)
		assert.NotEmpty(t, name, identifier)
		assert.Equal(t, strings.TrimSpace(name), name, identifier)
		assert.NotContains(t, name, "Unreleased", identifier)
	}
}

// encoding/json keeps the last of two equal keys without a word.
func TestTablesHaveNoDuplicates(t *testing.T) {
	assert.Len(t, keys(t, appleJSON, "devices"), len(appleNames()))

	var specs struct {
		Pages map[string][]string `json:"pages"`
	}
	require.NoError(t, json.Unmarshal(appleSpecsJSON, &specs))
	assert.Len(t, keys(t, appleSpecsJSON, "pages"), len(specs.Pages))
}

// keys lists the keys of the object under the name, equal ones included.
func keys(t *testing.T, table []byte, name string) []string {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(table))
	for {
		token, err := decoder.Token()
		require.NoError(t, err)
		if token == name {
			break
		}
	}
	_, err := decoder.Token()
	require.NoError(t, err)
	var found []string
	for decoder.More() {
		token, err := decoder.Token()
		require.NoError(t, err)
		key, ok := token.(string)
		require.True(t, ok)
		found = append(found, key)
		var value json.RawMessage
		require.NoError(t, decoder.Decode(&value))
	}
	return found
}

func TestSpecsURL(t *testing.T) {
	for identifier, want := range map[string]string{
		"iPad12,1":      "https://support.apple.com/111898",
		"iPhone17,1":    "https://support.apple.com/121031",
		"iPad16,3":      "https://support.apple.com/119892",
		"iPad16,3-A":    "https://support.apple.com/119892",
		"Mac18,3":       "https://support.apple.com/148298",
		"Mac14,8":       "https://support.apple.com/111343", // two products, one page
		"MacBookAir7,2": "",                                 // two products, a page each
		"Watch1,1":      "",
		"VirtualMac2,1": "",
		"iPhone99,1":    "",
		"arm64":         "",
	} {
		got, err := LookupAppleDevice(identifier)
		require.NoError(t, err)
		assert.Equal(t, want, got.SpecsURL, identifier)
	}
}

func TestSpecsTable(t *testing.T) {
	var table struct {
		Pages map[string][]string `json:"pages"`
	}
	require.NoError(t, json.Unmarshal(appleSpecsJSON, &table))
	require.Greater(t, len(table.Pages), 200)
	total := 0
	for number, identifiers := range table.Pages {
		assert.Regexp(t, `^[0-9]{6}$`, number)
		assert.NotEmpty(t, identifiers, number)
		for _, identifier := range identifiers {
			assert.Contains(t, appleNames(), identifier, number)
		}
		total += len(identifiers)
	}
	assert.Len(t, appleSpecs(), total, "an identifier is on two pages")
}

func FuzzLookupAppleDevice(f *testing.F) {
	for _, seed := range []string{"iPhone17,1", "iPad16,3-A", "arm64", "", "Mac1,"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, identifier string) {
		got, err := LookupAppleDevice(identifier)
		if err != nil {
			assert.Zero(t, got)
			return
		}
		assert.LessOrEqual(t, len(identifier), 25)
		assert.Equal(t, got.Known, got.Name != "")
	})
}
