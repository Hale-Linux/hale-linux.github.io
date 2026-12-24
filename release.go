package main

// release is what can be had today. It is the only place to change when something comes out:
// the version, the button and the size on every page come from here.
var release = Release{
	Version:  "0.2.1",
	Stage:    "beta",
	Download: "",
	Size:     words{"1,97 GB", "1.97 GB"},
	Sum:      "0ee52e3c61b1ea03d7e34ab6ec7e121b633f2b6ddd945b6bf1e46b3c27498c37",
}

// Release says what is out.
type Release struct {
	Version  string
	Stage    string // "beta", or empty for a version without such a label
	Download string // address of the medium; the button appears once it is set
	Own      string // the same under Hale's own name; the page takes this one as soon as it answers
	Size     words
	Sum      string // SHA-256 of the medium
}
