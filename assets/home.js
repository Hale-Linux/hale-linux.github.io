// The two things that move on the front page: the field that types, and the ring that is held.
"use strict";
const lines = document.currentScript?.dataset.lines.split("|") ?? document.querySelector("script[data-lines]").dataset.lines.split("|");
const typed = document.getElementById("typed");
const wait = ms => new Promise(done => setTimeout(done, ms));

async function type() {
    for (let n = 1; ; n = (n + 1) % lines.length) {
        await wait(3200);
        typed.textContent = "";
        for (const letter of lines[n]) {
            typed.textContent += letter;
            await wait(38 + Math.random() * 50);
        }
    }
}
if (!matchMedia("(prefers-reduced-motion: reduce)").matches) {
    type();
}

const hold = document.getElementById("hold"), text = document.getElementById("hold-text");
let timer = 0;
function press() {
    if (timer || hold.classList.contains("done")) {
        return;
    }
    hold.classList.add("held");
    text.textContent = hold.dataset.idle;
    timer = setTimeout(() => {
        timer = 0;
        hold.classList.replace("held", "done");
        text.textContent = hold.dataset.done;
        setTimeout(() => {
            hold.classList.remove("done");
            text.textContent = hold.dataset.idle;
        }, 5000);
    }, 2000);
}
function release() {
    if (timer) {
        clearTimeout(timer);
        timer = 0;
        hold.classList.remove("held");
        text.textContent = hold.dataset.early;
    }
}
const key = event => event.key === "Enter" || event.key === " ";
hold.addEventListener("pointerdown", event => { if (event.button === 0) press(); });
for (const end of ["pointerup", "pointerleave", "pointercancel", "blur"]) {
    hold.addEventListener(end, release);
}
hold.addEventListener("contextmenu", event => event.preventDefault());
hold.addEventListener("keydown", event => { if (key(event)) { event.preventDefault(); press(); } });
hold.addEventListener("keyup", event => { if (key(event)) release(); });
