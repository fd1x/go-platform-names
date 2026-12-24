// Package platformnames turns the model identifier a device reports, such as
// iPhone17,1, into the name it is sold under, such as iPhone 16 Pro, and the
// type of device it is.
//
// The table is embedded, so a lookup never touches the network. Only Apple's
// identifiers are covered so far. Android devices report a manufacturer and a
// model code instead, so they would get a function and a data file of their own
// and answer with the same Device.
package platformnames

import (
	_ "embed"
	"encoding/json"
	"errors"
	"regexp"
	"sync"
)

// ErrMalformed is returned for input that cannot be a model identifier. It
// never contains the input.
var ErrMalformed = errors.New("platformnames: malformed model identifier")

// Type is the kind of device, in words that can be shown to people.
type Type string

// The types a lookup answers with. TypeUnknown is empty.
const (
	TypeUnknown     Type = ""
	TypeIPhone      Type = "iPhone"
	TypeIPad        Type = "iPad"
	TypeIPodTouch   Type = "iPod touch"
	TypeMac         Type = "Mac"
	TypeAppleWatch  Type = "Apple Watch"
	TypeAppleTV     Type = "Apple TV"
	TypeAppleVision Type = "Apple Vision"
	TypeSimulator   Type = "Simulator"
)

// Device is what is known about a model identifier.
type Device struct {
	// Identifier is the identifier that was looked up, as it was given.
	Identifier string
	// Name is the name the device is sold under, and empty when Known is
	// false. Products that share an identifier are joined with " or ".
	Name string
	// Type may be set when Known is false: iPhone99,1 is an iPhone.
	Type Type
	// Known says whether the identifier is in the table, or a simulator's.
	Known bool
}

// String returns the name, or the identifier when there is none.
func (d Device) String() string {
	if d.Known {
		return d.Name
	}
	return d.Identifier
}

// Xcode lists some iPads twice, with -A and -B after the identifier.
var appleIdentifier = regexp.MustCompile(`^([A-Za-z]{1,16})[0-9]{1,3},[0-9]{1,3}(-[AB])?$`)

var applePrefixes = map[string]Type{
	"iPhone":        TypeIPhone,
	"iPad":          TypeIPad,
	"iPod":          TypeIPodTouch,
	"Watch":         TypeAppleWatch,
	"AppleTV":       TypeAppleTV,
	"RealityDevice": TypeAppleVision,
	"Mac":           TypeMac,
	"MacBook":       TypeMac,
	"MacBookAir":    TypeMac,
	"MacBookPro":    TypeMac,
	"MacPro":        TypeMac,
	"Macmini":       TypeMac,
	"iMac":          TypeMac,
	"iMacPro":       TypeMac,
	"Xserve":        TypeMac,
	"ADP":           TypeMac,
	"VirtualMac":    TypeMac,
}

//go:embed data/apple.json
var appleJSON []byte

var appleNames = sync.OnceValue(func() map[string]string {
	var table struct {
		Devices map[string]string `json:"devices"`
	}
	if err := json.Unmarshal(appleJSON, &table); err != nil {
		panic("platformnames: embedded table: " + err.Error())
	}
	return table.Devices
})

// LookupAppleDevice looks up the identifier an Apple device reports in hw.machine
// (hw.model on a Mac). The spelling is exact, capitals included.
//
// An identifier that is well formed but not in the table is no error: the
// Device has Known false, and its Type when the prefix tells it. The
// architectures a simulator reports in place of an identifier (arm64, x86_64,
// i386) are answered as a simulator. An ending -A or -B, which Xcode lists for
// some iPads, is ignored. The only error is ErrMalformed.
func LookupAppleDevice(identifier string) (Device, error) {
	switch identifier {
	case "arm64", "x86_64", "i386":
		return Device{Identifier: identifier, Name: "Simulator", Type: TypeSimulator, Known: true}, nil
	}

	parts := appleIdentifier.FindStringSubmatch(identifier)
	if parts == nil {
		return Device{}, ErrMalformed
	}
	name, known := appleNames()[identifier[:len(identifier)-len(parts[2])]]
	return Device{Identifier: identifier, Name: name, Type: applePrefixes[parts[1]], Known: known}, nil
}
