package platformnames_test

import (
	"fmt"

	platformnames "github.com/fd1x/go-platform-names"
)

func ExampleLookupAppleDevice() {
	for _, identifier := range []string{"iPhone17,1", "iPhone99,1", "not a device"} {
		device, err := platformnames.LookupAppleDevice(identifier)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Printf("%s: %q, %s, known: %t\n", identifier, device.Name, device.Type, device.Known)
	}
	// Output:
	// iPhone17,1: "iPhone 16 Pro", iPhone, known: true
	// iPhone99,1: "", iPhone, known: false
	// platformnames: malformed model identifier
}
