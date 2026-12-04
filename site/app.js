(() => {
  const doc = document;
  const reducedMotion = window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;

  // 0. macOS Segmented Control sliding pill indicator
  function setupSegmentedControl(container, buttonSelector, isActiveFn) {
    if (!container) return () => {};
    const buttons = [...container.querySelectorAll(buttonSelector)];
    if (!buttons.length) return () => {};

    const indicator = doc.createElement("span");
    indicator.className = "seg-indicator";
    indicator.setAttribute("aria-hidden", "true");
    container.prepend(indicator);
    container.classList.add("has-indicator");

    const update = () => {
      const active = buttons.find(isActiveFn) || buttons[0];
      if (!active) return;
      // Only glide on single-row layout; fallback cleanly if wrapped on narrow screens
      const wrapped = active.offsetTop > 8;
      if (wrapped) {
        container.classList.remove("has-indicator");
        indicator.style.opacity = "0";
        return;
      }
      container.classList.add("has-indicator");
      indicator.style.opacity = "1";
      indicator.style.width = `${active.offsetWidth}px`;
      indicator.style.transform = `translate3d(${active.offsetLeft}px, 0, 0)`;
    };

    requestAnimationFrame(update);
    window.addEventListener("resize", update, { passive: true });
    return update;
  }

  // 1. Showcase Light/Dark + View Tab switcher (with sliding macOS segmented pill & arrow-key support)
  const appFrame = doc.getElementById("app-frame");
  const showcaseImg = doc.getElementById("showcase-img");
  const showcaseCaption = doc.getElementById("showcase-caption");
  const viewTabsWrap = doc.querySelector(".view-tabs");
  const themePillWrap = doc.querySelector(".theme-pill");
  const viewTabs = [...doc.querySelectorAll("[data-view-tab]")];
  const themeButtons = [...doc.querySelectorAll("[data-theme-mode]")];
  const themedImages = [...doc.querySelectorAll("img[data-light-src][data-dark-src]")];

  const syncViewIndicator = setupSegmentedControl(
    viewTabsWrap,
    "[data-view-tab]",
    (btn) => btn.getAttribute("aria-selected") === "true"
  );
  const syncThemeIndicator = setupSegmentedControl(
    themePillWrap,
    "[data-theme-mode]",
    (btn) => btn.getAttribute("aria-pressed") === "true"
  );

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
    syncViewIndicator();
    syncThemeIndicator();
  }

  function selectTab(tab) {
    activeTab = tab;
    for (const item of viewTabs) {
      item.setAttribute("aria-selected", String(item === tab));
    }
    applyShowcase(true);
  }

  for (const [index, tab] of viewTabs.entries()) {
    tab.addEventListener("click", () => selectTab(tab));
    tab.addEventListener("keydown", (event) => {
      if (event.key !== "ArrowRight" && event.key !== "ArrowLeft") return;
      event.preventDefault();
      const nextIndex = (index + (event.key === "ArrowRight" ? 1 : -1) + viewTabs.length) % viewTabs.length;
      const nextTab = viewTabs[nextIndex];
      if (nextTab) {
        selectTab(nextTab);
        nextTab.focus();
      }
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

  // 2. macOS-style scroll choreography (staggered reveal, disabled under Reduced Motion)
  if (!reducedMotion && "IntersectionObserver" in window) {
    const revealGroups = [
      ".hero-badge-pill, .hero .display-title, .hero .lead, .hero .hero-actions, .showcase-wrap",
      ".bento-grid .bento-tile",
      ".dark-steps .dark-card, .dark-gateway",
      ".faq-wrap, .closing-cta .container",
    ];

    const revealNodes = [];
    for (const selector of revealGroups) {
      const nodes = [...doc.querySelectorAll(selector)];
      nodes.forEach((node, idx) => {
        node.setAttribute("data-reveal", "");
        node.style.setProperty("--reveal-delay", `${Math.min(idx * 55, 220)}ms`);
        revealNodes.push(node);
      });
    }

    doc.documentElement.classList.add("js-motion");

    const revealObserver = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (!entry.isIntersecting) continue;
          entry.target.classList.add("is-revealed");
          revealObserver.unobserve(entry.target);
        }
      },
      { rootMargin: "0px 0px -8% 0px", threshold: 0.05 }
    );

    for (const node of revealNodes) {
      revealObserver.observe(node);
    }
  }

  // 3. Click-to-zoom full-resolution screenshot lightbox (macOS Quick Look spring)
  const zoomables = [...doc.querySelectorAll("[data-zoomable]")];
  if (zoomables.length && typeof HTMLDialogElement !== "undefined") {
    const dialog = doc.createElement("dialog");
    dialog.className = "lightbox";
    dialog.setAttribute("aria-label", doc.documentElement.lang === "zh-CN" ? "查看大图" : "Full-size screenshot");
    dialog.innerHTML =
      '<div class="lightbox-inner"><button class="lightbox-close" type="button" aria-label="Close">✕</button><img alt="" /></div>';
    doc.body.appendChild(dialog);

    const lightImg = dialog.querySelector("img");
    const closeBtn = dialog.querySelector(".lightbox-close");
    const closeDialog = () => dialog.close();

    closeBtn.addEventListener("click", closeDialog);
    dialog.addEventListener("click", (event) => {
      if (event.target === dialog) closeDialog();
    });

    for (const img of zoomables) {
      img.addEventListener("click", () => {
        lightImg.src = img.currentSrc || img.src;
        lightImg.alt = img.alt || "";
        dialog.showModal();
      });
    }
  }

  // 4. Download split-button dropdown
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

  // 5. Interactive Kinpin / Gateway preview toggle
  const gatewayToggle = doc.getElementById("gateway-toggle");
  const gatewayStatusText = doc.getElementById("gateway-status-text");
  const gatewayNote = doc.getElementById("gateway-note");
  const statusDot = doc.querySelector(".gateway-status .status-dot");
  if (gatewayToggle && gatewayStatusText && gatewayNote) {
    gatewayToggle.addEventListener("click", () => {
      const next = gatewayToggle.getAttribute("aria-checked") !== "true";
      gatewayToggle.setAttribute("aria-checked", String(next));
      if (statusDot) statusDot.classList.toggle("is-off", !next);
      gatewayStatusText.textContent = next
        ? gatewayToggle.dataset.onLabel || "Verified · Online"
        : gatewayToggle.dataset.offLabel || "Local Kubo only";
      gatewayNote.textContent = next
        ? gatewayToggle.dataset.onNote || ""
        : gatewayToggle.dataset.offNote || "";
    });
  }

  // 6. Copy buttons with visual confirmation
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

  // 7. FAQ Accordion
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

  // 8. Header nav scroll-spy via IntersectionObserver
  const navLinks = [...doc.querySelectorAll('.header-nav a[href^="#"]')];
  const sections = navLinks
    .map((link) => ({ link, target: doc.querySelector(link.getAttribute("href")) }))
    .filter((item) => item.target);

  if (sections.length && "IntersectionObserver" in window) {
    const observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (!entry.isIntersecting) continue;
          for (const item of sections) {
            item.link.classList.toggle("is-active", item.target === entry.target);
          }
        }
      },
      { rootMargin: "-30% 0px -55% 0px", threshold: 0 }
    );
    for (const item of sections) observer.observe(item.target);
  }

  // 9. Gentle language suggestion toast (EN page -> ZH browser)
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
