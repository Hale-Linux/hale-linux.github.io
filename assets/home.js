// The two things that move on the front page: the desktop at the top, played once, and the ring that is held.
// Without this script the desktop stands in its last state and says the same.
"use strict";
const wait = ms => new Promise(done => setTimeout(done, ms));

const stage = document.getElementById("stage"), typed = document.getElementById("typed"), again = document.getElementById("again");
const still = matchMedia("(prefers-reduced-motion: reduce)");
async function play() {
    again.hidden = true;
    typed.textContent = "";
    stage.dataset.phase = "typing";
    await wait(900);
    for (const letter of stage.querySelector(".wish").textContent) {
        typed.textContent += letter;
        await wait(45 + Math.random() * 45);
    }
    await wait(600);
    typed.textContent = typed.dataset.work;
    stage.dataset.phase = "working";
    await wait(3600);
    typed.textContent = typed.dataset.done;
    stage.dataset.phase = "done";
    again.hidden = false;
}
if (!still.matches) {
    play();
}
again.addEventListener("click", () => play().then(() => again.focus({preventScroll: true})));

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
