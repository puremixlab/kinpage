(() => {
  const doc = document;
  const reducedMotion = window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;

  // 1. Showcase Light/Dark + View Tab switcher with subtle optical swap
  const appFrame = doc.getElementById("app-frame");
  const showcaseImg = doc.getElementById("showcase-img");
  const showcaseCaption = doc.getElementById("showcase-caption");
  const viewTabs = [...doc.querySelectorAll("[data-view-tab]")];
  const themeButtons = [...doc.querySelectorAll("[data-theme-mode]")];
  const themedImages = [...doc.querySelectorAll("img[data-light-src][data-dark-src]")];

  let activeTheme = "light";
  let activeTab = viewTabs[0] || null;
  let swapTimer = 0;

  function applyShowcase(animate = false) {
    if (appFrame) {
      appFrame.classList.toggle("is-dark", activeTheme === "dark");
    }
    if (activeTab && showcaseImg) {
      const nextSrc = activeTheme === "dark" ? activeTab.dataset.darkSrc : activeTab.dataset.lightSrc;
      if (nextSrc && showcaseImg.getAttribute("src") !== nextSrc) {
        if (animate && !reducedMotion) {
          clearTimeout(swapTimer);
          showcaseImg.classList.add("is-swapping");
          swapTimer = window.setTimeout(() => {
            showcaseImg.src = nextSrc;
            if (activeTab.dataset.alt) showcaseImg.alt = activeTab.dataset.alt;
            requestAnimationFrame(() => showcaseImg.classList.remove("is-swapping"));
          }, 90);
        } else {
          showcaseImg.src = nextSrc;
          if (activeTab.dataset.alt) showcaseImg.alt = activeTab.dataset.alt;
        }
      }
      if (showcaseCaption && activeTab.dataset.caption) {
        showcaseCaption.textContent = activeTab.dataset.caption;
      }
    }
    for (const img of themedImages) {
      img.src = activeTheme === "dark" ? img.dataset.darkSrc : img.dataset.lightSrc;
    }
    for (const btn of themeButtons) {
      btn.setAttribute("aria-pressed", String(btn.dataset.themeMode === activeTheme));
    }
  }

  for (const tab of viewTabs) {
    tab.addEventListener("click", () => {
      activeTab = tab;
      for (const item of viewTabs) {
        item.setAttribute("aria-selected", String(item === tab));
      }
      applyShowcase(true);
    });
  }

  for (const btn of themeButtons) {
    btn.addEventListener("click", () => {
      activeTheme = btn.dataset.themeMode === "dark" ? "dark" : "light";
      applyShowcase(true);
    });
  }

  if (window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches) {
    activeTheme = "dark";
    applyShowcase(false);
  }

  // 2. Download split-button dropdown
  const caret = doc.getElementById("download-caret");
  const menu = doc.getElementById("download-menu");
  if (caret && menu) {
    const closeMenu = () => {
      menu.hidden = true;
      caret.setAttribute("aria-expanded", "false");
    };
    caret.addEventListener("click", (event) => {
      event.stopPropagation();
      const willOpen = menu.hidden;
      menu.hidden = !willOpen;
      caret.setAttribute("aria-expanded", String(willOpen));
    });
    doc.addEventListener("click", (event) => {
      if (!menu.hidden && !menu.contains(event.target) && event.target !== caret) {
        closeMenu();
      }
    });
    doc.addEventListener("keydown", (event) => {
      if (event.key === "Escape" && !menu.hidden) {
        closeMenu();
        caret.focus();
      }
    });
  }

  // 3. Interactive Kinpin / Gateway preview toggle
  const gatewayToggle = doc.getElementById("gateway-toggle");
  const gatewayStatusText = doc.getElementById("gateway-status-text");
  const gatewayNote = doc.getElementById("gateway-note");
  if (gatewayToggle && gatewayStatusText && gatewayNote) {
    gatewayToggle.addEventListener("click", () => {
      const next = gatewayToggle.getAttribute("aria-checked") !== "true";
      gatewayToggle.setAttribute("aria-checked", String(next));
      gatewayStatusText.textContent = next
        ? gatewayToggle.dataset.onLabel || "Verified · Online"
        : gatewayToggle.dataset.offLabel || "Local Kubo only";
      gatewayNote.textContent = next
        ? gatewayToggle.dataset.onNote || ""
        : gatewayToggle.dataset.offNote || "";
    });
  }

  // 4. Copy buttons with visual confirmation
  for (const btn of doc.querySelectorAll("[data-copy-text]")) {
    btn.addEventListener("click", async () => {
      const value = btn.dataset.copyText || "";
      const original = btn.textContent;
      try {
        await navigator.clipboard.writeText(value);
        btn.textContent = btn.dataset.copiedLabel || "Copied";
        btn.classList.add("is-copied");
        setTimeout(() => {
          btn.textContent = original;
          btn.classList.remove("is-copied");
        }, 1600);
      } catch {
        btn.textContent = original;
      }
    });
  }

  // 5. FAQ Accordion
  for (const trigger of doc.querySelectorAll(".faq-trigger")) {
    trigger.addEventListener("click", () => {
      const panelId = trigger.getAttribute("aria-controls");
      const panel = panelId ? doc.getElementById(panelId) : null;
      if (!panel) return;
      const expanded = trigger.getAttribute("aria-expanded") === "true";
      trigger.setAttribute("aria-expanded", String(!expanded));
      panel.hidden = expanded;
    });
  }

  // 6. Gentle language suggestion toast (EN page -> ZH browser)
  const toast = doc.getElementById("lang-toast");
  const toastClose = doc.getElementById("lang-toast-close");
  if (toast && toastClose) {
    const dismissed = sessionStorage.getItem("kinpage-lang-toast-dismissed") === "1";
    const prefersZh = (navigator.language || "").toLowerCase().startsWith("zh");
    if (!dismissed && prefersZh) {
      toast.hidden = false;
    }
    toastClose.addEventListener("click", () => {
      toast.hidden = true;
      sessionStorage.setItem("kinpage-lang-toast-dismissed", "1");
    });
  }
})();
