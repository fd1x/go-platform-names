# AGENTS.md — go-platform-names

A Go module that names a device from the model identifier it reports. It is public and general: nothing about what uses it belongs here.

## Build & Test

**Always use Taskfile commands; never run bare `go`.** `task test`, `task lint`.

## Conventions

- **Standard library only**, apart from testify in tests, and no network at run time.
- **Never edit `data/apple.json` by hand**: `task refresh` rewrites it. What AppleDB has wrong goes into `data/apple-corrections.json`, with one
  of Apple's own pages as its source; the refresh applies it, and says when AppleDB has changed since.
- **Never guess a name.** An identifier without a source stays out, and is answered with its type alone.
- **Never copy a list without a license, nor Xcode's device list**: `task compare-xcode` only compares with it. After a refresh, run it, and check
  new Macs, which Xcode does not list, against Apple's support pages. Then correct the dates and the unconfirmed models in `README.md`.
- **`data/apple-specs.json` is kept by hand**: the number of a specifications page and the identifiers it is for. Never guess one: the page's title has to name the device.
  An identifier whose products have different pages gets none. After a change, and now and then, run `task check-specs`; it asks Apple one page a second, so never in CI.
  A new device needs its page added after `task refresh`, and the counts in `README.md` with it.
- **Input comes from strangers**: `ErrMalformed` never repeats it.
- **Android gets a function and a data file of its own** (`LookupAndroidDevice`, by manufacturer and model code) that answers with the same `Device`.

## Known problems

- AppleDB files the T1 chip of some MacBook Pros under `Watch2,5`; the refresh leaves it out.
- A device's `hw.machine` and a simulator's differ in kind: the simulator gives the Mac's architecture, so the simulated model is not known.
- Whether a device ever reports the `-A` and `-B` endings Xcode lists for some models is not confirmed. They are read as the identifier without them.
