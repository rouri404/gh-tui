(() => {
  document.documentElement.classList.add("js");
  const labels = [
    "Limit login attempts, sample/api #42, review requested. Next: review.",
    "Fix menu focus, sample/web #17, team review requested.",
    "Switch blog font, demo/site #3, ready to merge.",
    "Cache account lookups, sample/api #39, CI failed.",
    "Document API timeouts, sample/docs #8, assigned to you.",
    "nightly.yml, demo/backup, scheduled run missing for 3 days.",
  ];
  const desktopStates = Array.from(document.querySelectorAll(".desktop-state"));
  const mobileStates = Array.from(document.querySelectorAll(".mobile-state"));
  const position = document.querySelector("#demo-position");
  const terminal = document.querySelector(".terminal-shell");
  const count = desktopStates.length;
  let selected = 0;

  function showState(index) {
    selected = Math.max(0, Math.min(index, count - 1));
    for (const [states, visible] of [
      [desktopStates, matchMedia("(min-width: 1081px)").matches],
      [mobileStates, matchMedia("(max-width: 1080px)").matches],
    ]) {
      states.forEach((state, stateIndex) => {
        const isVisible = visible && stateIndex === selected;
        state.hidden = !isVisible;
        state.setAttribute("aria-hidden", "true");
      });
    }
    position.textContent = `${selected + 1} of ${count}. ${labels[selected]}`;
  }

  function move(direction) {
    showState(selected + direction);
  }

  function terminalInView() {
    const box = terminal.getBoundingClientRect();
    const visible = Math.min(box.bottom, innerHeight) - Math.max(box.top, 0);
    return visible >= Math.min(box.height, innerHeight) * 0.5;
  }

  document.addEventListener("keydown", (event) => {
    if (event.altKey || event.ctrlKey || event.metaKey) return;
    const key = event.key.toLowerCase();
    if (key !== "j" && key !== "k" && key !== "g") return;
    if (event.target instanceof HTMLElement &&
        (event.target.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(event.target.tagName))) return;
    if (!terminalInView()) return;
    event.preventDefault();
    if (key === "j") move(1);
    if (key === "k") move(-1);
    if (key === "g") showState(count - 1);
  });

  document.querySelectorAll(".key-button").forEach((button) => {
    button.addEventListener("click", () => {
      switch (button.dataset.action) {
        case "next":
          move(1);
          break;
        case "previous":
          move(-1);
          break;
        case "last":
          showState(count - 1);
          break;
      }
    });
  });

  document.querySelector('[data-action="try"]').addEventListener("click", (event) => {
    event.preventDefault();
    document.querySelector("#terminal").scrollIntoView({ behavior: "auto" });
    terminal.focus({ preventScroll: true });
  });

  const copyStatus = document.querySelector("#copy-status");
  document.querySelectorAll(".copy-button").forEach((button) => {
    button.addEventListener("click", async () => {
      const command = document.querySelector(`#${button.dataset.copy}`).textContent.trim();
      try {
        await navigator.clipboard.writeText(command);
        copyStatus.textContent = "Command copied.";
        button.textContent = "Copied";
      } catch {
        copyStatus.textContent = "Copy failed. Select the command and copy it.";
        button.textContent = "Select it";
      }
      setTimeout(() => { button.textContent = "Copy"; }, 2000);
    });
  });

  showState(0);
  matchMedia("(min-width: 1081px)").addEventListener("change", () => showState(selected));
})();
