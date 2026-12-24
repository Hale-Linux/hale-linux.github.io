package main

// release is what can be had today. It is the only place to change when something comes out:
// the version, the button and the size on every page come from here.
var release = Release{
	Version:  "0.2",
	Stage:    "beta",
	Download: "",
	Size:     words{"1,97 GB", "1.97 GB"},
	Sum:      "552b611f87b34204afbb1be9db05cdd3337446760314c2da06ca0086547effc1",
}

// Release says what is out.
type Release struct {
	Version  string
	Stage    string // "beta", or empty for a version without such a label
	Download string // address of the medium; the button appears once it is set
	Size     words
	Sum      string // SHA-256 of the medium
}
