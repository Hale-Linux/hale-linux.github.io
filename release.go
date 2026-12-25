package main

import "path"

// release is the medium that can be had today. It is the only place to change when a new one comes out:
// the version, the button and the size on every page come from here. A newer Hale needs no change:
// assets/version.js puts its number in the place of this one.
var release = Release{
	Version:  "0.2.2",
	Stage:    "beta",
	Download: "https://pub-9fe0b9f8fe914821bce89027b3e02a00.r2.dev/hale-0.2.2.iso",
	Own:      "https://hale.memocpp.com/hale-0.2.2.iso",
	Size:     words{"2,00 GB", "2.00 GB"},
	Sum:      "6a59b9a9b715382c8e7f608dfcd3eb8d42e46a6e67dc119502630545199f68a3",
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

// File is the name of the medium. It has a number of its own, which can be older than the newest Hale.
func (r Release) File() string { return path.Base(r.Download) }
