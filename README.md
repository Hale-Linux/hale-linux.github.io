# The website of Hale

https://hale-linux.github.io, in English and Turkish.

The front page is `templates/home.html`; its everyday examples and its questions are in `content.go`. What can be
had today is in `release.go` and nowhere else: put the address of the medium into `Download` and the button appears,
set `Updates` when the first update is out. The later features have their text in `templates/later.html` and a switch
each. The documents are not here: they come from the repository
[hale](https://github.com/Hale-Linux/hale), and the site takes them over within six hours, or at once
with *Run workflow* under *Actions*.

    go run .          # builds into build/, with ../hale beside this repository
    go test .         # every link and every heading that a link names

The fonts are under the SIL Open Font License, see `assets/fonts`.

## Licence

GPL-3.0-or-later, see `LICENSE`. The texts and pictures are under CC BY-SA 4.0.
