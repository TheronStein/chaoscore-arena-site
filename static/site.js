// static/site.js
// System: arena-site
// Picked state for htmx panels, and the map-group filter.
(() => {
  const reduceMotion = matchMedia("(prefers-reduced-motion: reduce)");

  document.addEventListener("click", (e) => {
    const pick = e.target.closest("[data-pick]");
    if (pick) {
      const list = pick.closest("nav, ul");
      list?.querySelectorAll("[data-pick][aria-current]").forEach((a) => a.removeAttribute("aria-current"));
      pick.setAttribute("aria-current", "true");
    }
    const filter = e.target.closest("[data-filter]");
    if (!filter) return;
    const section = filter.closest("#maps");
    if (!section) return;
    const group = filter.dataset.filter;
    section.dataset.group = group;
    section.querySelectorAll("[data-filter]").forEach((b) => b.setAttribute("aria-selected", b === filter ? "true" : "false"));
    section.querySelectorAll(".mapgrid").forEach((ul) => {
      ul.hidden = ul.dataset.group !== group;
    });
  });

  document.addEventListener("htmx:afterSwap", (e) => {
    const panel = e.detail.target;
    if (!panel?.matches("#mode-panel, #map-panel")) return;
    const heading = panel.querySelector("[tabindex='-1']");
    heading?.focus({ preventScroll: true });
    const top = panel.getBoundingClientRect().top;
    if (top < 0 || top > innerHeight * 0.55) {
      panel.scrollIntoView({ behavior: reduceMotion.matches ? "auto" : "smooth", block: "start" });
    }
  });
})();

// Keep native playback available without JavaScript and on playback failure.
function setupStudio() {
  document.querySelectorAll("[data-rex]").forEach((button) => {
    if (button.onclick) return;
    const figure = button.closest("figure");
    figure.classList.remove("playing");
    button.textContent = "Play call";
    const audio = button.previousElementSibling;
    audio.controls = false;
    button.hidden = false;
    const transcript = figure.querySelector("details");
    const calls = figure.parentElement.querySelectorAll("[data-call]");
    calls.forEach((link) => {
      link.onclick = (event) => {
        if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
        event.preventDefault();
        if (audio.src !== link.href) {
          audio.pause();
          audio.src = link.href;
          audio.setAttribute("aria-label", "Rex Volt · " + link.textContent);
          transcript.querySelector("span").textContent = "“" + link.dataset.call + "”";
          calls.forEach((item) => item.removeAttribute("aria-current"));
          link.setAttribute("aria-current", "true");
        }
        button.click();
      };
    });
    button.onclick = async () => {
      if (!audio.paused) return audio.pause();
      try {
        await audio.play();
      } catch {
        button.hidden = true;
        audio.controls = true;
      }
    };
    audio.onplay = () => {
      button.textContent = "Pause call";
      figure.classList.add("playing");
    };
    audio.onpause = () => {
      button.textContent = "Play call";
      figure.classList.remove("playing");
    };
  });
}
setupStudio();
document.addEventListener("htmx:load", setupStudio);
document.addEventListener("htmx:historyRestore", setupStudio);

// Each example is independent of the player's career and of browser history.
function setupSeries() {
  document.querySelectorAll(".scorekeeper").forEach((panel) => {
    if (panel.onclick) return;
    const score = [0, 0];
    const choices = panel.querySelectorAll("[data-win]");
    const venues = ["Something Epic", "Ros Duel", "Something Epic"];
    function render() {
      const games = score[0] + score[1];
      const winner = score.indexOf(2);
      const next = winner < 0 ? `Game ${games + 1} at ${venues[games]}` :
        `Seed ${winner === 0 ? 2 : 7} wins the series`;
      panel.querySelector("output").value = `${score.join("–")} · ${next}`;
      choices.forEach((button) => { button.disabled = winner >= 0; });
    }
    panel.onclick = (event) => {
      if (event.target.matches("[data-reset]")) score.fill(0);
      else if (event.target.matches("[data-win]")) score[event.target.dataset.win]++;
      else return;
      render();
    };
    render();
    panel.hidden = false;
  });
}
setupSeries();
document.addEventListener("htmx:load", setupSeries);
document.addEventListener("htmx:historyRestore", setupSeries);

// A detached player survives boosted page swaps and history restores.
(() => {
  const theme = new Audio();
  theme.preload = "none";
  theme.loop = true;
  const pauseKey = "arena.theme.paused";
  let needsGesture = false;
  let voice;
  let movie;
  let resumeTheme = false;

  function restoreMusic() {
    if (!resumeTheme) return;
    resumeTheme = false;
    playTheme();
  }

  function setupTrailer() {
    const video = document.querySelector("#trailer video");
    if (movie === video) return;
    // A boosted navigation can remove a playing video before its pause event.
    movie?.pause();
    movie = video;
    restoreMusic();
    if (!video) return;
    const figure = video.closest("figure");
    const button = figure.querySelector("[data-roll]");
    const watch = document.querySelector("[data-watch]");
    figure.classList.remove("started", "playing");
    video.controls = false;
    button.hidden = false;
    button.textContent = "Play trailer";
    function play() {
      video.play().catch((error) => {
        if (error.name === "AbortError") return;
        video.controls = true;
        button.hidden = true;
        if (movie === video) restoreMusic();
      });
    }
    button.onclick = () => video.paused ? play() : video.pause();
    if (watch) watch.onclick = (event) => {
      if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
      event.preventDefault();
      figure.scrollIntoView({ block: "center", behavior: "instant" });
      button.focus({ preventScroll: true });
      play();
    };
    video.onplay = () => {
      if (movie !== video || video.paused) return;
      video.controls = true;
      figure.classList.add("started", "playing");
      button.textContent = "Pause trailer";
      voice?.pause();
      if (!theme.paused) {
        resumeTheme = true;
        theme.pause();
      }
    };
    video.onpause = video.onended = () => {
      if (movie !== video || !video.paused) return;
      figure.classList.remove("playing");
      button.textContent = video.ended ? "Replay trailer" : "Resume trailer";
      restoreMusic();
    };
  }

  function retryAutoplay(event) {
    if (!needsGesture || !event.isTrusted || (movie && !movie.paused)) return;
    if (!event.target.closest("[data-theme], #trailer, [data-watch]")) playTheme();
  }

  function syncTheme() {
    const button = document.querySelector("[data-theme]");
    if (!button) return;
    button.hidden = false;
    button.setAttribute("aria-pressed", String(!theme.paused));
    button.title = (theme.paused ? "Play" : "Pause") + " main menu theme";
    if (voice && !voice.isConnected) {
      voice.pause();
      voice = null;
    }
    theme.volume = voice && !voice.paused ? 0.06 : 0.35;
  }
  async function playTheme() {
    const button = document.querySelector("[data-theme]");
    if (!button) return;
    needsGesture = false;
    if (!theme.src) theme.src = button.dataset.theme;
    try {
      await theme.play();
    } catch (error) {
      if (error.name === "AbortError") return;
      // A blocked autoplay request can be retried in a trusted user gesture.
      if (error.name === "NotAllowedError") {
        needsGesture = true;
        return;
      }
      syncTheme();
      button.querySelector("b").textContent = "Retry";
      button.title = "Theme unavailable. Click to retry.";
      theme.removeAttribute("src");
    }
  }
  document.addEventListener("click", (event) => {
    if (!event.target.closest("[data-theme]")) {
      retryAutoplay(event);
      return;
    }
    const pause = !theme.paused;
    if (pause) theme.pause();
    else {
      resumeTheme = false;
      movie?.pause();
      playTheme();
    }
    try {
      if (pause) sessionStorage.setItem(pauseKey, "1");
      else sessionStorage.removeItem(pauseKey);
    } catch { /* Storage can be disabled. Playback still works in this document. */ }
  }, true);
  document.addEventListener("keydown", (event) => {
    if (event.repeat || event.ctrlKey || event.metaKey || event.altKey || event.key === "Escape") return;
    retryAutoplay(event);
  });
  theme.onplay = () => {
    syncTheme();
    document.querySelector("[data-theme] b").textContent = "Menu theme";
  };
  theme.onpause = syncTheme;
  for (const event of ["play", "pause"]) {
    document.addEventListener(event, (e) => {
      if (!e.target.matches("audio")) return;
      if (event === "play") movie?.pause();
      voice = e.target;
      syncTheme();
    }, true);
  }
  setupTrailer();
  document.addEventListener("htmx:load", setupTrailer);
  document.addEventListener("htmx:historyRestore", setupTrailer);
  document.addEventListener("htmx:load", syncTheme);
  document.addEventListener("htmx:historyRestore", syncTheme);
  syncTheme();
  try {
    if (sessionStorage.getItem(pauseKey)) return;
  } catch { /* Default to autoplay when storage is disabled. */ }
  playTheme();
})();
