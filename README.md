# The website of Hale

https://hale-linux.github.io, in English and Turkish.

The front page is `templates/home.html`. The documents are not here: they come from the repository
[hale](https://github.com/Hale-Linux/hale), and the site takes them over within six hours, or at once
with *Run workflow* under *Actions*.

    go run .          # builds into build/, with ../hale beside this repository
    go test .         # every link and every heading that a link names

The fonts are under the SIL Open Font License, see `assets/fonts`.
