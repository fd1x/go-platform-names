# go-platform-names

> Go module that turns the model identifier a device reports, such as `iPhone17,1`, into its name, `iPhone 16 Pro`, and its type. It only needs the standard library, and never the network.

## Table of Contents

<!-- TOC -->
- [go-platform-names](#go-platform-names)
  - [Table of Contents](#table-of-contents)
  - [Requirements](#requirements)
    - [Development requirements](#development-requirements)
  - [Usage](#usage)
    - [Install](#install)
    - [Look up an identifier](#look-up-an-identifier)
    - [Technical specifications](#technical-specifications)
    - [What it covers](#what-it-covers)
  - [Notes](#notes)
    - [Where the names come from](#where-the-names-come-from)
    - [What is not confirmed](#what-is-not-confirmed)
    - [Trademarks](#trademarks)
    - [Development](#development)
  - [Author Information](#author-information)
  - [License](#license)
<!-- TOC -->

## Requirements

- Go `v1.27.5` or [newer](https://go.dev/dl/).

### Development requirements

- Task `v3.55.0` or [newer](https://taskfile.dev/docs/installation).
- golangci-lint `v2.16.0` or [newer](https://golangci-lint.run/welcome/install/), for `task lint`.
- govulncheck `v1.11.0` or [newer](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck), for `task lint`.
- Git, for `task refresh`; macOS with Xcode, for `task compare-xcode`.

## Usage

### Install

```shell
go get github.com/fd1x/go-platform-names
```

### Look up an identifier

```go
import platformnames "github.com/fd1x/go-platform-names"

device, err := platformnames.LookupAppleDevice("iPhone17,1")
if err != nil {
    return err // platformnames.ErrMalformed: this is no model identifier
}
fmt.Println(device.Name, device.Type, device.Known) // iPhone 16 Pro iPhone true
```

| Input | `Name` | `Type` | `Known` | Error |
| --- | --- | --- | --- | --- |
| `iPhone17,1` | `iPhone 16 Pro` | `iPhone` | `true` | none |
| `iPhone99,1` (not in the table) | empty | `iPhone` | `false` | none |
| `Toaster1,1` (unknown prefix) | empty | empty | `false` | none |
| `arm64`, `x86_64`, `i386` | `Simulator` | `Simulator` | `true` | none |
| Anything else | empty | empty | `false` | `ErrMalformed` |

`device.String()` is the name, or the identifier when there is no name. An identifier that several products share has all their names,
joined with "or": `MacBook Air (13-inch, Early 2015) or MacBook Air (13-inch, 2017)`.

A simulator reports the Mac's architecture. A Mac's own identifier is in `hw.model`; its `hw.machine` is `arm64` or `x86_64`, which is answered as a
simulator here.

### Technical specifications

`device.SpecsURL` is the address of Apple's technical specifications: `https://support.apple.com/111898` for `iPad12,1`. It names no language, so
Apple opens it in the reader's own.

It is empty for 51 of the 444 identifiers:

- **Several products share the identifier, and each has a page of its own.** The identifier cannot tell which one it is, so there is no link: 30 Macs, such as
  `MacBookAir7,2`, `MacBookPro15,1` and `iMac12,1`; `Watch1,1` and `Watch1,2`, also sold as Sport and Edition; and `iPod5,1`, also sold with 16 GB and no rear camera.
- **No page could be proven:** `MacBook1,1`, `MacBookAir1,1`, `MacBookPro1,1`, `MacBookPro1,2`, `MacBookPro2,1`, `MacBookPro2,2`, `MacBookPro4,1`, `MacBookPro5,1`,
  `MacPro1,1`, `MacPro2,1`, `iMac4,2`, `iMac13,3`, `Xserve1,1`, `Xserve2,1` and `Xserve3,1`.
- **Never on sale as such:** `ADP2,1`, `ADP3,2` and `VirtualMac2,1`.

### What it covers

iPhone, iPad, iPod touch, Apple Watch, Apple TV, Apple Vision Pro, and Macs since the first with an Intel processor. PowerPC Macs, HomePod,
displays and accessories are left out, and so are devices that were never released. Android is not covered yet.

## Notes

### Where the names come from

The table, `data/apple.json`, is made from [AppleDB](https://github.com/littlebyteorg/appledb), which is under the
[MIT license](LICENSE-APPLEDB). The file names the commit and its date; the first version has the data of 2026-12-23. AppleDB's names are
kept as they are, so an iPad says whether it has a cellular modem.

`data/apple-corrections.json` holds what Apple's own pages contradict, each with its source:

- the 24-inch model with M6 is `Mac18,3` or `Mac18,4` on [Apple's page](https://support.apple.com/en-us/108054), and `Mac18,2` in AppleDB;
- the first `MacPro5,1` is from mid 2010 on [Apple's page](https://support.apple.com/en-us/102887), and from late 2010 in AppleDB.

The table was compared on 2026-12-24 with two of Apple's own sources, from which nothing was copied but those corrections:

- the device list in Xcode 27.3, for iPhone, iPad, iPod touch, Apple Watch, Apple TV and Apple Vision Pro: no differences;
- Apple's support pages for identifying a Mac, for the Macs they list: the same models, though AppleDB often says more, such as the chip.

`data/apple-specs.json` has the numbers of Apple's specifications pages, collected on 2026-12-27 from its pages for identifying a device and its
[index of manuals and specifications](https://support.apple.com/en-us/docs). Only the numbers were taken, no text. A page is in when it names the device: for most Macs, Apple gives the
identifier beside the link; for all others, the page's title names the same product. All 248 pages answered that day.

### What is not confirmed

For 48 of the 444 identifiers there is AppleDB's word alone, because neither of Apple's sources lists them:

- `Mac17,5` (MacBook Neo);
- `Xserve1,1` to `Xserve3,1`, most other Macs from before 2009, and a few later variants, such as `iMac11,1`, `iMac13,3`, `iMac14,3`, `Macmini5,3` and `MacBookPro5,4`;
- the oldest other devices, which Xcode no longer lists, such as `iPhone1,1`, `iPad1,1` and `AppleTV2,1`;
- the Developer Transition Kits (`ADP`) and Apple's virtual machine (`VirtualMac2,1`).

### Trademarks

iPhone, iPad, Mac, Apple Watch and the other product names are trademarks of their owners. This module has nothing to do with Apple: Apple
neither made nor endorses it.

### Development

```shell
task test          # go test -race ./...
task lint          # gofmt, golangci-lint, govulncheck; text linters where the maintainers' tooling is
task refresh       # rewrite the table from AppleDB's newest commit, and list what changed
task compare-xcode # list where the installed Xcode names a device differently
task check-specs   # ask Apple whether every specifications page still has the right title; takes about five minutes
```

See the [contributing guidelines](https://github.com/fd1x/.github/blob/main/CONTRIBUTING.md). A missing or wrong name is best fixed in
AppleDB first; a correction here needs one of Apple's own pages as its source.

## Author Information

This module is maintained by the contributors listed on [GitHub](https://github.com/fd1x/go-platform-names/graphs/contributors).

## License

Licensed under the Apache License, Version 2.0 (the "License").

You may obtain a copy of the License at [apache.org/licenses/LICENSE-2.0](http://www.apache.org/licenses/LICENSE-2.0).

Unless required by applicable law or agreed to in writing, software distributed under the License is distributed on an _"AS IS"_ basis, without WARRANTIES or conditions of any kind, either express or implied.

See the License for the specific language governing permissions and limitations under the License.

The data taken from AppleDB is under the MIT license; see [LICENSE-APPLEDB](LICENSE-APPLEDB).

<!-- fd1x README format v1.6 -->
