(() => {
  document.documentElement.classList.add("js");
  const labels = [
    "Limit login attempts, sample/api #42, review requested. Next: review.",
    "Fix menu focus, sample/web #17, team review requested. Next: review.",
    "Switch blog font, demo/site #3, ready to merge. Next: merge.",
    "Cache account lookups, sample/api #39, CI failed. Next: fix checks.",
    "Document API timeouts, sample/docs #8, assigned to you. Next: open.",
    "nightly.yml, demo/backup, scheduled run missing for 3 days. Next: view workflow.",
  ];
  for (const render of document.querySelectorAll(".go-state")) {
    const walker = document.createTreeWalker(render, NodeFilter.SHOW_TEXT);
    const texts = [];
    while (walker.nextNode()) texts.push(walker.currentNode);
    for (let text of texts) {
      let at = text.data.indexOf("▯");
      while (at >= 0) {
        const symbol = text.splitText(at);
        text = symbol.splitText(1);
        const hole = document.createElement("span");
        hole.className = "term-symbol term-hole";
        symbol.replaceWith(hole);
        hole.append(symbol);
        at = text.data.indexOf("▯");
      }
    }
  }
  document.querySelector(".theme-toggle").addEventListener("click", () => {
    const root = document.documentElement;
    const dark = root.dataset.theme
      ? root.dataset.theme === "dark"
      : matchMedia("(prefers-color-scheme: dark)").matches;
    root.dataset.theme = dark ? "light" : "dark";
  });
  const desktopStates = Array.from(document.querySelectorAll(".desktop-state"));
  const mobileStates = Array.from(document.querySelectorAll(".mobile-state"));
  const position = document.querySelector("#demo-position");
  const terminal = document.querySelector(".terminal-shell");
  const previous = document.querySelector('[data-action="previous"]');
  const next = document.querySelector('[data-action="next"]');
  const count = desktopStates.length;
  let selected = count - 1;

  function showState(index) {
    const target = Math.max(0, Math.min(index, count - 1));
    if (target === selected) return;
    selected = target;
    for (const states of [desktopStates, mobileStates]) {
      states.forEach((state, stateIndex) => {
        state.hidden = stateIndex !== selected;
      });
    }
    previous.setAttribute("aria-disabled", String(selected === 0));
    next.setAttribute("aria-disabled", String(selected === count - 1));
    document.querySelector(".keys p").textContent = selected === 0
      ? "Press J to move down the queue."
      : "Press K to move up the queue.";
    position.textContent = `${selected + 1} of ${count}. ${labels[selected]}`;
  }

  function terminalInView() {
    const box = terminal.getBoundingClientRect();
    const visible = Math.min(box.bottom, innerHeight) - Math.max(box.top, 0);
    return visible >= Math.min(box.height, innerHeight) * 0.5;
  }

  document.addEventListener("keydown", (event) => {
    if (event.altKey || event.ctrlKey || event.metaKey) return;
    const targets = { j: selected + 1, k: selected - 1, g: 0, G: count - 1 };
    if (!Object.hasOwn(targets, event.key)) return;
    if (event.target instanceof HTMLElement &&
        (event.target.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(event.target.tagName))) return;
    if (!terminalInView()) return;
    event.preventDefault();
    showState(targets[event.key]);
  });

  previous.addEventListener("click", () => showState(selected - 1));
  next.addEventListener("click", () => showState(selected + 1));

  const copyStatus = document.querySelector("#copy-status");
  document.querySelectorAll(".copy-button").forEach((button) => {
    let reset;
    button.addEventListener("click", async () => {
      const source = document.querySelector(`#${button.dataset.copy}`);
      clearTimeout(reset);
      try {
        await navigator.clipboard.writeText(source.textContent.trim());
        copyStatus.textContent = "Commands copied.";
        button.textContent = "Copied";
      } catch {
        // Some browsers refuse the clipboard API; copying a selection still works there.
        getSelection().selectAllChildren(source);
        const copied = document.execCommand("copy");
        if (copied) getSelection().removeAllRanges();
        copyStatus.textContent = copied ? "Commands copied." : "Copy failed. The commands are selected; copy them from the page.";
        button.textContent = copied ? "Copied" : "Select it";
      }
      reset = setTimeout(() => { button.textContent = "Copy"; }, 2000);
    });
  });

  const week = document.querySelector(".week");
  if ("IntersectionObserver" in window && !matchMedia("(prefers-reduced-motion: reduce)").matches) {
    week.classList.add("armed");
    const observer = new IntersectionObserver((entries) => {
      if (!entries.some((entry) => entry.intersectionRatio >= 0.9)) return;
      week.classList.add("play");
      observer.disconnect();
    }, { threshold: 0.9 });
    observer.observe(week);
  }
})();
