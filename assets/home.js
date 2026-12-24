// The two things that answer on the front page: the sentences that repaint it, and the ring that is held; and which address the
// download comes from. Without this script the page stands in its first design and says the same.
"use strict";
const root = document.documentElement, desk = document.getElementById("desk"), deskName = document.getElementById("desk-name");
const wishes = [...document.querySelectorAll(".wishes button")];
const still = matchMedia("(prefers-reduced-motion: reduce)");
const picture = look => `/assets/looks/${look}.webp`;

function wear(button) {
    root.dataset.look = button.dataset.look;
    desk.src = picture(button.dataset.look);
    deskName.textContent = button.dataset.name;
    wishes.forEach(b => b.setAttribute("aria-pressed", b === button));
    document.querySelector("meta[name=theme-color]").content = getComputedStyle(root).getPropertyValue("--ground").trim();
}
// The newest choice wins: a picture that arrives late must not bring an older one back.
let newest;
async function choose(button) {
    newest = button;
    const next = new Image();
    next.src = picture(button.dataset.look);
    await next.decode().catch(() => {});
    if (newest !== button) {
        return;
    }
    try { sessionStorage.setItem("look", button.dataset.look); } catch { /* the choice then ends with this page */ }
    if (!document.startViewTransition || still.matches) {
        wear(button);
        return;
    }
    const at = button.getBoundingClientRect();
    root.style.setProperty("--x", `${at.x + at.width / 2}px`);
    root.style.setProperty("--y", `${at.y + at.height / 2}px`);
    document.startViewTransition(() => wear(button));
}
wishes.forEach(button => button.addEventListener("click", () => choose(button)));
const kept = wishes.find(button => button.dataset.look === root.dataset.look);
if (kept) {
    wear(kept);
} else {
    wear(wishes[0]);
}

const hold = document.getElementById("hold"), text = document.getElementById("hold-text");
let timer = 0;
function press() {
    if (timer || hold.classList.contains("done")) {
        return;
    }
    hold.classList.add("held");
    text.innerHTML = hold.dataset.idle;
    timer = setTimeout(() => {
        timer = 0;
        hold.classList.replace("held", "done");
        text.innerHTML = hold.dataset.done;
        setTimeout(() => {
            hold.classList.remove("done");
            text.innerHTML = hold.dataset.idle;
        }, 5000);
    }, 2000);
}
function release() {
    if (timer) {
        clearTimeout(timer);
        timer = 0;
        hold.classList.remove("held");
        text.innerHTML = hold.dataset.early;
    }
}
// Some networks cut connections to the storage's own address, not every time. Hale's name is used instead as soon as it answers;
// until then the page says what to do.
for (const get of document.querySelectorAll("a[data-own]")) {
    fetch(get.dataset.own, { method: "HEAD", mode: "no-cors" }).then(
        () => { get.href = get.dataset.own; },
        () => { get.parentElement.querySelector(".cut").hidden = false; });
}

const key = event => event.key === "Enter" || event.key === " ";
hold.addEventListener("pointerdown", event => { if (event.button === 0) press(); });
for (const end of ["pointerup", "pointerleave", "pointercancel", "blur"]) {
    hold.addEventListener(end, release);
}
hold.addEventListener("contextmenu", event => event.preventDefault());
hold.addEventListener("keydown", event => { if (key(event)) { event.preventDefault(); press(); } });
hold.addEventListener("keyup", event => { if (key(event)) release(); });
