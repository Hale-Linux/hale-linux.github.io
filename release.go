package main

// release is what can be had today. It is the only place to change when something comes out:
// the front page takes its button, its status and its sentences from here.
var release = Release{
	Version:  "0.2",
	Download: "", // the address of the installation medium; the button appears once it is set
	Updates:  false,

	Design: false,
	Panel:  false,
	Apps:   false,
}

// Release says what is out. Whatever is off is told as being in preparation, or not told at all.
type Release struct {
	Version  string
	Download string // address of the medium, empty while there is none
	Updates  bool   // the first update has been published

	// Being built. Each has its text in templates/later.html and is not on the page while it is off.
	Design bool // changing the design by talking or from a picture
	Panel  bool // the side panel with Memo
	Apps   bool // Hale's own small apps
}

// More is true when at least one of the later features is out.
func (r Release) More() bool { return r.Design || r.Panel || r.Apps }
