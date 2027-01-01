(() => {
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
        state.setAttribute("aria-hidden", String(!isVisible));
      });
    }
    position.textContent = `${selected + 1} / ${count}`;
  }

  function move(direction) {
    showState(selected + direction);
  }

  document.addEventListener("keydown", (event) => {
    if (event.altKey || event.ctrlKey || event.metaKey) return;
    const key = event.key.toLowerCase();
    if (key !== "j" && key !== "k" && key !== "g") return;
    if (event.target instanceof HTMLElement &&
        (event.target.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(event.target.tagName))) return;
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

  document.querySelector('[data-action="try"]').addEventListener("click", () => {
    document.querySelector("#terminal").scrollIntoView({ behavior: "auto" });
    terminal.focus({ preventScroll: true });
  });

  const quietWindow = document.querySelector(".quiet-window");
  const quietNote = document.querySelector("#quiet-note");
  const revealQuietNote = () => { quietNote.hidden = false; };
  const hideQuietNote = () => { quietNote.hidden = true; };
  quietWindow.addEventListener("mouseenter", revealQuietNote);
  quietWindow.addEventListener("mouseleave", hideQuietNote);
  quietWindow.addEventListener("focus", revealQuietNote);
  quietWindow.addEventListener("blur", hideQuietNote);
  quietWindow.addEventListener("click", revealQuietNote);
  quietWindow.addEventListener("keydown", (event) => {
    if (event.key !== "Enter" && event.key !== " ") return;
    event.preventDefault();
    revealQuietNote();
  });

  const copyStatus = document.querySelector("#copy-status");
  document.querySelectorAll(".copy-button").forEach((button) => {
    button.addEventListener("click", async () => {
      const command = document.querySelector(`#${button.dataset.copy}`).textContent.trim();
      try {
        await navigator.clipboard.writeText(command);
        copyStatus.textContent = "Command copied.";
      } catch {
        copyStatus.textContent = "Copy failed. Select the command and copy it.";
      }
    });
  });

  showState(0);
  matchMedia("(min-width: 1081px)").addEventListener("change", () => showState(selected));
})();
