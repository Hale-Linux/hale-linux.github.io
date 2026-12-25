// The number of the newest Hale. A tag brings one without a change to these pages, so the number that stands in them can be an
// older one. Without an answer it stays.
fetch("https://api.github.com/repos/Hale-Linux/image/releases/latest").then(answer => answer.json()).then(({ tag_name: newest }) => {
    if (!/^\d+(\.\d+)+$/.test(newest)) return;
    for (const number of document.querySelectorAll("[data-newest]")) number.textContent = newest;
}).catch(() => {});
