/**
 * @brief Embedded responsive web dashboard, interactive history histogram, mobile tab navigator, dual-storage theme manager, reverse-proxy auth banner, and Web Push client.
 * @details Polls same-origin ./api/v1/status and ./api/v1/monitoring/history, renders live CPU, memory, and swap hero telemetry cards and a rounded three-series inline SVG CPU/memory/swap histogram with drag-brush preview, 2-finger touch pinch, horizontal pan, bucket-anchored zoom, manages prefers-color-scheme themes persisted to localStorage and first-party cookies with cross-tab sync, manages mobile bottom tab navigation, surfaces a dedicated HTTP 401/403 re-authentication and mTLS client-certificate banner with reload and automatic recovery, registers ./sw.js (scope "./", updateViaCache "none") for Web Push, and emits deduplicated foreground fallback alerts.
 * @satisfies PRJ-013 PRJ-018 PRJ-021 PRJ-024 CTN-016 CTN-020 DES-114 DES-126 DES-132 DES-141 DES-142 DES-155 DES-168 REQ-068 REQ-071 REQ-088 REQ-095 REQ-096 REQ-097 REQ-098 REQ-114 REQ-115 REQ-116 REQ-117 REQ-141 REQ-157 REQ-162 REQ-163
 */
(function () {
  "use strict";

  const THEME_STORAGE_KEY = "systemmonitor-theme-mode";
  const THEME_COOKIE_NAME = "systemmonitor_theme_mode";
  const TAB_STORAGE_KEY = "systemmonitor-active-tab";
  const TAB_COOKIE_NAME = "systemmonitor_active_tab";
  const THEME_COLORS = {
    light: "#f2f6fa",
    dark: "#03142a",
  };
  const VALID_THEME_MODES = ["auto", "light", "dark"];
  const VALID_TABS = ["dashboard", "history", "alert", "system"];
  const HISTORY_WINDOWS = ["1h", "2h", "6h", "24h", "3d", "7d"];
  const HISTORY_DEFAULT_BUCKETS = 72;
  const HISTORY_MIN_ZOOM_SPAN_SEC = 30;
  const HISTORY_MAX_ZOOM_SPAN_SEC = 7 * 86400;
  const HISTORY_REFRESH_MS = 10000;
  const CHART_WIDTH = 800;
  const CHART_HEIGHT = 280;
  const CHART_PAD_LEFT = 46;
  const CHART_PAD_RIGHT = 16;
  const CHART_PAD_TOP = 16;
  const CHART_PAD_BOTTOM = 38;
  const CHART_PLOT_WIDTH = CHART_WIDTH - CHART_PAD_LEFT - CHART_PAD_RIGHT;
  const CHART_PLOT_HEIGHT = CHART_HEIGHT - CHART_PAD_TOP - CHART_PAD_BOTTOM;

  const byId = (id) => document.getElementById(id);

  let currentThemeMode = "auto";
  let currentActiveTab = "dashboard";
  let themeMediaQuery = null;
  let restBaseUrl = "";

  function apiPath(suffix) {
    return (restBaseUrl || ".") + suffix;
  }

  /**
   * @brief Check whether an HTTP status code indicates reverse-proxy authentication or mTLS authorization failure.
   * @param {number} status HTTP response status code.
   * @return {boolean} True for HTTP 401 or 403.
   * @satisfies REQ-162
   */
  function isAuthStatus(status) {
    return status === 401 || status === 403;
  }

  /**
   * @brief Display the reverse-proxy re-authentication and mTLS client-certificate banner on HTTP 401/403.
   * @param {number} statusCode HTTP status code (401 or 403).
   * @satisfies REQ-162
   */
  function showAuthBanner(statusCode) {
    const authBanner = byId("auth-banner");
    if (authBanner && authBanner.classList) {
      authBanner.classList.remove("hidden");
    }
    setText(
      "auth-banner-text",
      "Proxy returned HTTP " + statusCode + ". Reload to re-authenticate or re-present your mTLS client certificate."
    );
    const errBanner = byId("error-banner");
    if (errBanner && errBanner.classList) {
      errBanner.classList.add("hidden");
    }
    const pill = byId("connection-status");
    if (pill) {
      pill.className = "pill pill-warn";
      pill.textContent = "Auth required";
    }
  }

  /**
   * @brief Hide the reverse-proxy re-authentication banner once an authenticated status fetch succeeds.
   * @satisfies REQ-163
   */
  function hideAuthBanner() {
    const authBanner = byId("auth-banner");
    if (authBanner && authBanner.classList) {
      authBanner.classList.add("hidden");
    }
  }

  /**
   * @brief Wire the reload button inside the HTTP 401/403 authentication banner.
   * @satisfies REQ-162
   */
  function initAuthBanner() {
    const reloadBtn = byId("auth-reload-btn");
    if (reloadBtn && typeof reloadBtn.addEventListener === "function") {
      reloadBtn.addEventListener("click", function () {
        if (typeof window !== "undefined" && window && window.location && typeof window.location.reload === "function") {
          window.location.reload();
        }
      });
    }
  }
  let pushState = {
    supported: false,
    serverEnabled: false,
    publicKey: "",
    subscribed: false,
    busy: false,
    registration: null,
  };
  let initialEventsSeeded = false;
  const seenEventKeys = new Set();
  const historyState = {
    selectedWindow: "1h",
    zoomFrom: null,
    zoomTo: null,
    buckets: HISTORY_DEFAULT_BUCKETS,
    requestSeq: 0,
    lastFetchMs: 0,
    data: null,
    hoveredIndex: -1,
    dragging: false,
    dragStartX: 0,
    dragCurrentX: 0,
    suppressNextClick: false,
    touchZoomMode: false,
    pinchActive: false,
    pinchStartDist: 0,
    pinchLastDist: 0,
    pinchMidRatio: 0.5,
    touchPanActive: false,
    touchStartX: 0,
    touchStartY: 0,
    touchLastX: 0,
    bucketBgEls: [],
    crosshairEl: null,
    brushEl: null,
  };

  function safeReadStorage(key) {
    try {
      if (typeof localStorage !== "undefined" && localStorage && typeof localStorage.getItem === "function") {
        return localStorage.getItem(key);
      }
    } catch {
      return null;
    }
    return null;
  }

  function safeWriteStorage(key, value) {
    try {
      if (typeof localStorage !== "undefined" && localStorage && typeof localStorage.setItem === "function") {
        localStorage.setItem(key, value);
      }
    } catch {
      // Ignore private-browsing storage restrictions.
    }
  }

  /**
   * @brief Read one named first-party cookie value safely.
   * @satisfies REQ-095 REQ-096
   */
  function safeReadCookie(name) {
    try {
      if (typeof document === "undefined" || !document || typeof document.cookie !== "string") {
        return null;
      }
      const prefix = name + "=";
      const parts = document.cookie.split(";");
      for (const rawPart of parts) {
        const part = rawPart.trim();
        if (part.startsWith(prefix)) {
          return decodeURIComponent(part.slice(prefix.length));
        }
      }
    } catch {
      return null;
    }
    return null;
  }

  /**
   * @brief Persist one first-party preference cookie with Lax SameSite and 1-year Max-Age.
   * @satisfies REQ-095 REQ-096
   */
  function safeWriteCookie(name, value) {
    try {
      if (typeof document !== "undefined" && document) {
        document.cookie = name + "=" + encodeURIComponent(value) + "; Max-Age=31536000; Path=/; SameSite=Lax";
      }
    } catch {
      // Ignore restricted cookie contexts.
    }
  }

  /**
   * @brief Read a client preference from localStorage with first-party cookie fallback.
   * @satisfies REQ-095 REQ-096
   */
  function readPersistentPref(storageKey, cookieName, allowed) {
    const stored = safeReadStorage(storageKey);
    if (stored && allowed.includes(stored)) {
      return stored;
    }
    const cookieVal = safeReadCookie(cookieName);
    if (cookieVal && allowed.includes(cookieVal)) {
      return cookieVal;
    }
    return null;
  }

  /**
   * @brief Write a client preference to both localStorage and first-party cookie storage.
   * @satisfies REQ-095 REQ-096
   */
  function writePersistentPref(storageKey, cookieName, value) {
    safeWriteStorage(storageKey, value);
    safeWriteCookie(cookieName, value);
  }

  function resolveEffectiveTheme(mode) {
    if (mode === "light" || mode === "dark") {
      return mode;
    }
    if (themeMediaQuery && themeMediaQuery.matches) {
      return "dark";
    }
    return "light";
  }

  /**
   * @brief Apply the requested theme mode to document root, theme-color meta, buttons, and settings status.
   * @satisfies REQ-095
   */
  function applyTheme(mode) {
    currentThemeMode = VALID_THEME_MODES.includes(mode) ? mode : "auto";
    const resolved = resolveEffectiveTheme(currentThemeMode);

    if (document.documentElement && typeof document.documentElement.setAttribute === "function") {
      document.documentElement.setAttribute("data-theme", resolved);
    }
    const metaTheme = byId("meta-theme-color");
    if (metaTheme && typeof metaTheme.setAttribute === "function") {
      metaTheme.setAttribute("content", THEME_COLORS[resolved] || THEME_COLORS.light);
    }

    for (const candidate of VALID_THEME_MODES) {
      const btn = byId("theme-" + candidate);
      if (!btn) {
        continue;
      }
      const isSelected = candidate === currentThemeMode;
      if (btn.classList) {
        if (isSelected) {
          btn.classList.add("active");
        } else {
          btn.classList.remove("active");
        }
      }
      if (typeof btn.setAttribute === "function") {
        btn.setAttribute("aria-pressed", isSelected ? "true" : "false");
      }
    }

    setText(
      "settings-theme-status",
      currentThemeMode === "auto" ? "auto (" + resolved + ")" : resolved
    );
  }

  /**
   * @brief Initialize theme detection, dual-storage persistence, OS media listener, and cross-tab sync.
   * @satisfies REQ-095
   */
  function initTheme() {
    if (typeof window !== "undefined" && window && typeof window.matchMedia === "function") {
      themeMediaQuery = window.matchMedia("(prefers-color-scheme: dark)");
      const onThemeChange = () => {
        if (currentThemeMode === "auto") {
          applyTheme("auto");
        }
      };
      if (themeMediaQuery && typeof themeMediaQuery.addEventListener === "function") {
        themeMediaQuery.addEventListener("change", onThemeChange);
      } else if (themeMediaQuery && typeof themeMediaQuery.addListener === "function") {
        themeMediaQuery.addListener(onThemeChange);
      }
    }

    const saved = readPersistentPref(THEME_STORAGE_KEY, THEME_COOKIE_NAME, VALID_THEME_MODES);
    applyTheme(saved || "auto");

    for (const candidate of VALID_THEME_MODES) {
      const btn = byId("theme-" + candidate);
      if (btn && typeof btn.addEventListener === "function") {
        btn.addEventListener("click", () => {
          writePersistentPref(THEME_STORAGE_KEY, THEME_COOKIE_NAME, candidate);
          applyTheme(candidate);
        });
      }
    }

    if (typeof window !== "undefined" && window && typeof window.addEventListener === "function") {
      window.addEventListener("storage", (evt) => {
        if (evt && evt.key === THEME_STORAGE_KEY && VALID_THEME_MODES.includes(evt.newValue)) {
          safeWriteCookie(THEME_COOKIE_NAME, evt.newValue);
          applyTheme(evt.newValue);
        }
      });
    }
  }

  /**
   * @brief Activate one mobile bottom navigation tab panel and sync ARIA tab states.
   * @satisfies REQ-096
   */
  function applyActiveTab(tabId) {
    currentActiveTab = VALID_TABS.includes(tabId) ? tabId : "dashboard";

    for (const candidate of VALID_TABS) {
      const isSelected = candidate === currentActiveTab;
      const panel = byId("tab-panel-" + candidate);
      if (panel && panel.classList) {
        if (isSelected) {
          panel.classList.add("tab-active");
        } else {
          panel.classList.remove("tab-active");
        }
      }
      const btn = byId("tab-btn-" + candidate);
      if (btn) {
        if (btn.classList) {
          if (isSelected) {
            btn.classList.add("active");
          } else {
            btn.classList.remove("active");
          }
        }
        if (typeof btn.setAttribute === "function") {
          btn.setAttribute("aria-selected", isSelected ? "true" : "false");
        }
      }
    }
  }

  /**
   * @brief Initialize mobile bottom tab navigation with persistent active tab state.
   * @satisfies REQ-096
   */
  function initMobileTabs() {
    const savedTab = readPersistentPref(TAB_STORAGE_KEY, TAB_COOKIE_NAME, VALID_TABS);
    applyActiveTab(savedTab || "dashboard");

    for (const candidate of VALID_TABS) {
      const btn = byId("tab-btn-" + candidate);
      if (btn && typeof btn.addEventListener === "function") {
        btn.addEventListener("click", () => {
          writePersistentPref(TAB_STORAGE_KEY, TAB_COOKIE_NAME, candidate);
          applyActiveTab(candidate);
        });
      }
    }
  }

  function formatBytes(bytes) {
    if (typeof bytes !== "number" || !Number.isFinite(bytes) || bytes < 0) {
      return "--";
    }
    const units = ["B", "KiB", "MiB", "GiB", "TiB"];
    let value = bytes;
    let idx = 0;
    while (value >= 1024 && idx < units.length - 1) {
      value /= 1024;
      idx += 1;
    }
    return value.toFixed(idx === 0 ? 0 : 2) + " " + units[idx];
  }

  function formatDuration(seconds) {
    if (typeof seconds !== "number" || !Number.isFinite(seconds) || seconds < 0) {
      return "--";
    }
    const total = Math.floor(seconds);
    const days = Math.floor(total / 86400);
    const hours = Math.floor((total % 86400) / 3600);
    const mins = Math.floor((total % 3600) / 60);
    const secs = total % 60;
    const parts = [];
    if (days > 0) parts.push(days + "d");
    if (hours > 0 || parts.length > 0) parts.push(hours + "h");
    if (mins > 0 || parts.length > 0) parts.push(mins + "m");
    parts.push(secs + "s");
    return parts.join(" ");
  }

  function updateClock() {
    const now = new Date();
    setText("clock-local", now.toLocaleString());
    setText("clock-utc", "UTC " + now.toISOString().replace("T", " ").slice(0, 19));
  }

  function stateClass(state) {
    switch (state) {
      case "running":
      case "ok":
      case "sent":
      case "valid":
        return "pill pill-ok";
      case "expiring":
        return "pill pill-warn";
      case "standby":
      case "skipped":
      case "suppressed":
        return "pill pill-standby";
      case "error":
      case "expired":
      case "firing":
      case "failed":
      case "degraded":
      case "offline":
      case "maintenance":
        return "pill pill-error";
      default:
        return "pill pill-pending";
    }
  }

  function setText(id, value) {
    const el = byId(id);
    if (el) {
      el.textContent = value;
    }
  }

  function appendCell(tr, text) {
    const td = document.createElement("td");
    td.textContent = text;
    tr.appendChild(td);
  }

  function appendPillCell(tr, label, state) {
    const td = document.createElement("td");
    const badge = document.createElement("span");
    badge.className = stateClass(state);
    badge.textContent = label;
    td.appendChild(badge);
    tr.appendChild(td);
  }

  function urlBase64ToUint8Array(base64String) {
    const padding = "=".repeat((4 - (base64String.length % 4)) % 4);
    const base64 = (base64String + padding).replace(/-/g, "+").replace(/_/g, "/");
    const rawData = atob(base64);
    const outputArray = new Uint8Array(rawData.length);
    for (let i = 0; i < rawData.length; i += 1) {
      outputArray[i] = rawData.charCodeAt(i);
    }
    return outputArray;
  }

  function isIOSDevice() {
    if (typeof navigator === "undefined" || !navigator) {
      return false;
    }
    const ua = String(navigator.userAgent || "");
    if (/iPhone|iPad|iPod/i.test(ua)) {
      return true;
    }
    return navigator.platform === "MacIntel" && Number(navigator.maxTouchPoints || 0) > 1;
  }

  function isStandaloneMode() {
    if (typeof navigator !== "undefined" && navigator && navigator.standalone === true) {
      return true;
    }
    if (typeof window !== "undefined" && window && typeof window.matchMedia === "function") {
      const mq = window.matchMedia("(display-mode: standalone)");
      if (mq && mq.matches) {
        return true;
      }
    }
    return false;
  }

  function isSecureOrigin() {
    if (typeof window === "undefined" || !window) {
      return false;
    }
    if (typeof window.isSecureContext === "boolean") {
      return window.isSecureContext;
    }
    return false;
  }

  function showPushGuide(message) {
    const guide = byId("push-ios-guide");
    if (!guide) {
      return;
    }
    if (message) {
      guide.textContent = message;
      if (guide.classList) {
        guide.classList.remove("hidden");
      }
    } else {
      guide.textContent = "";
      if (guide.classList) {
        guide.classList.add("hidden");
      }
    }
  }

  /**
   * @brief Update the availability and status of the Web Push controls.
   * @satisfies REQ-160
   */
  function updatePushControlsUI(statusText) {
    const unavailable = pushState.busy || !pushState.supported || !pushState.serverEnabled;
    const btn = byId("push-toggle-btn");
    if (btn) {
      btn.disabled = unavailable;
      btn.textContent = pushState.subscribed ? "Disable Web Push" : "Enable Web Push";
    }
    const testBtn = byId("push-test-btn");
    if (testBtn) {
      testBtn.disabled = unavailable || !pushState.subscribed;
    }
    if (statusText) {
      setText("push-client-status", statusText);
    }
  }

  function hasPushRuntime() {
    return (
      typeof window !== "undefined" &&
      window &&
      typeof navigator !== "undefined" &&
      navigator &&
      "serviceWorker" in navigator &&
      navigator.serviceWorker &&
      typeof navigator.serviceWorker.register === "function"
    );
  }

  async function initWebPush() {
    const btn = byId("push-toggle-btn");
    if (btn && typeof btn.addEventListener === "function") {
      btn.addEventListener("click", handlePushToggleClick);
    }
    const testBtn = byId("push-test-btn");
    if (testBtn && typeof testBtn.addEventListener === "function") {
      testBtn.addEventListener("click", handlePushTestClick);
    }

    const ios = isIOSDevice();
    const standalone = isStandaloneMode();
    if (ios && !standalone) {
      showPushGuide(
        "On iPhone and iPad, tap Share -> Add to Home Screen and open the installed app over a secure HTTPS connection to enable background Web Push notifications."
      );
    } else if (!isSecureOrigin() && typeof window !== "undefined" && window && window.isSecureContext === false) {
      showPushGuide(
        "Background Web Push requires a secure HTTPS context (or localhost). Serve the dashboard behind TLS to subscribe remote devices."
      );
    } else {
      showPushGuide("");
    }

    if (!hasPushRuntime()) {
      pushState.supported = false;
      updatePushControlsUI(ios && !standalone ? "Install to Home Screen for Web Push" : "Web Push unavailable in this browser");
      return;
    }

    try {
      const cfgResp = await fetch(apiPath("/api/v1/push/config"), {
        credentials: "same-origin",
        cache: "no-store",
      });
      if (isAuthStatus(cfgResp.status)) {
        showAuthBanner(cfgResp.status);
        pushState.supported = false;
        updatePushControlsUI("Authentication required");
        return;
      }
      if (!cfgResp.ok) {
        throw new Error("HTTP " + cfgResp.status);
      }
      const pushCfg = await cfgResp.json();
      pushState.serverEnabled = Boolean(pushCfg.enabled);
      pushState.publicKey = typeof pushCfg.publicKey === "string" ? pushCfg.publicKey : "";
    } catch (err) {
      pushState.supported = false;
      updatePushControlsUI("Web Push config unavailable: " + err.message);
      return;
    }

    if (!pushState.serverEnabled || !pushState.publicKey) {
      pushState.supported = false;
      updatePushControlsUI("Web Push disabled on server");
      return;
    }

    try {
      const reg = await navigator.serviceWorker.register("./sw.js", {
        scope: "./",
        updateViaCache: "none",
      });
      pushState.registration = reg;
      const canPush = Boolean(reg && reg.pushManager && typeof reg.pushManager.getSubscription === "function");
      pushState.supported = canPush;
      if (!canPush) {
        updatePushControlsUI(ios && !standalone ? "Add to Home Screen to enable Push" : "PushManager unsupported");
        return;
      }
      const existing = await reg.pushManager.getSubscription();
      pushState.subscribed = Boolean(existing);
      updatePushControlsUI(
        pushState.subscribed ? "Background Web Push active on this device" : "Ready to enable background Web Push"
      );
    } catch (err) {
      pushState.supported = false;
      updatePushControlsUI("Service Worker registration failed: " + err.message);
    }
  }

  async function handlePushToggleClick() {
    if (pushState.busy || !pushState.registration || !pushState.registration.pushManager) {
      return;
    }
    pushState.busy = true;
    updatePushControlsUI(pushState.subscribed ? "Disabling Web Push..." : "Enabling Web Push...");

    try {
      if (pushState.subscribed) {
        const existing = await pushState.registration.pushManager.getSubscription();
        if (existing) {
          const endpoint = existing.endpoint;
          await existing.unsubscribe();
          const unsubResp = await fetch(apiPath("/api/v1/push/unsubscribe"), {
            method: "POST",
            credentials: "same-origin",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ endpoint }),
          });
          if (unsubResp && isAuthStatus(unsubResp.status)) {
            showAuthBanner(unsubResp.status);
            pushState.busy = false;
            updatePushControlsUI("Authentication required");
            return;
          }
        }
        pushState.subscribed = false;
        pushState.busy = false;
        updatePushControlsUI("Web Push disabled on this device");
        return;
      }

      if (typeof Notification !== "undefined" && Notification && typeof Notification.requestPermission === "function") {
        const permission = await Notification.requestPermission();
        if (permission !== "granted") {
          pushState.busy = false;
          updatePushControlsUI("Notification permission denied");
          return;
        }
      }

      const sub = await pushState.registration.pushManager.subscribe({
        userVisibleOnly: true,
        applicationServerKey: urlBase64ToUint8Array(pushState.publicKey),
      });
      const subJSON = typeof sub.toJSON === "function" ? sub.toJSON() : sub;
      const resp = await fetch(apiPath("/api/v1/push/subscribe"), {
        method: "POST",
        credentials: "same-origin",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(subJSON),
      });
      if (isAuthStatus(resp.status)) {
        showAuthBanner(resp.status);
        pushState.busy = false;
        updatePushControlsUI("Authentication required");
        return;
      }
      if (!resp.ok) {
        throw new Error("HTTP " + resp.status);
      }
      pushState.subscribed = true;
      pushState.busy = false;
      updatePushControlsUI("Background Web Push active on this device");
    } catch (err) {
      pushState.busy = false;
      updatePushControlsUI("Web Push update failed: " + err.message);
    }
  }

  /**
   * @brief Request one test notification for every registered device and the Pushover account and announce the per-channel result.
   * @satisfies REQ-158 REQ-159 REQ-160 REQ-161
   */
  async function handlePushTestClick() {
    if (pushState.busy || !pushState.supported || !pushState.serverEnabled || !pushState.subscribed) {
      return;
    }
    pushState.busy = true;
    updatePushControlsUI("Sending test notification...");

    try {
      const sub = await pushState.registration.pushManager.getSubscription();
      if (!sub) {
        pushState.subscribed = false;
        updatePushControlsUI("Enable Web Push to send a test notification.");
        return;
      }
      const response = await fetch(apiPath("/api/v1/push/test"), {
        method: "POST",
        credentials: "same-origin",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ endpoint: sub.endpoint }),
      });
      if (isAuthStatus(response.status)) {
        showAuthBanner(response.status);
        updatePushControlsUI("Authentication required");
        return;
      }
      const result = await response.json().catch(() => null);
      if (response.ok) {
        updatePushControlsUI(formatTestNotificationResult(result));
      } else {
        const reason = typeof result?.error === "string" ? result.error : "HTTP " + response.status;
        updatePushControlsUI("Test notification failed: " + reason);
      }
    } catch {
      updatePushControlsUI("Unable to send the test notification request.");
    } finally {
      pushState.busy = false;
      updatePushControlsUI();
    }
  }

  /**
   * @brief Describe the per-channel outcome of a test notification for the dashboard status line.
   * @param result Parsed JSON body of POST /api/v1/push/test.
   * @return Human-readable feedback naming the accepting channels and subscriber counts.
   * @satisfies REQ-159 REQ-160
   */
  function formatTestNotificationResult(result) {
    const data = result && typeof result === "object" ? result : {};
    const channels = Array.isArray(data.channels) ? data.channels.filter((c) => typeof c === "string") : [];
    const delivered = Number.isInteger(data.web_push_delivered) ? data.web_push_delivered : 0;
    const label = channels.length > 0 ? channels.join(" and ") : "no channel";
    let text = "Test notification sent via " + label;
    if (channels.indexOf("webpush") !== -1) {
      text += " (" + delivered + (delivered === 1 ? " subscriber" : " subscribers") + ")";
    }
    text += ".";
    if (data.status === "partial") {
      const errors = Array.isArray(data.errors) ? data.errors.filter((e) => typeof e === "string").join("; ") : "";
      text = "Test notification partially sent via " + label + "." + (errors ? " " + errors : "");
    }
    return text;
  }

  /**
   * @brief Emit deduplicated browser foreground fallback notifications for alert and service lifecycle events.
   * @satisfies REQ-098 REQ-122
   */
  function maybeEmitForegroundFallback(events) {
    if (!Array.isArray(events) || events.length === 0) {
      initialEventsSeeded = true;
      return;
    }
    if (!initialEventsSeeded) {
      for (const ev of events) {
        seenEventKeys.add((ev.timestamp || "") + "|" + (ev.key || "") + "|" + (ev.type || ""));
      }
      initialEventsSeeded = true;
      return;
    }
    const canNotify =
      !pushState.subscribed &&
      typeof Notification === "function" &&
      Notification.permission === "granted";

    for (const ev of events) {
      const eventKey = (ev.timestamp || "") + "|" + (ev.key || "") + "|" + (ev.type || "");
      if (seenEventKeys.has(eventKey)) {
        continue;
      }
      seenEventKeys.add(eventKey);
      if (seenEventKeys.size > 200) {
        const first = seenEventKeys.values().next().value;
        seenEventKeys.delete(first);
      }
      // @satisfies DES-148 REQ-122 REQ-132
      const isLifecycle =
        ev.type === "startup" ||
        ev.type === "reload" ||
        ev.type === "shutdown" ||
        ev.type === "update";
      const isNotifiableType =
        ev.type === "firing" ||
        ev.type === "resolved" ||
        ev.type === "repeat" ||
        isLifecycle;
      if (canNotify && isNotifiableType) {
        const tag = isLifecycle
          ? "systemmonitor:" + (ev.key || "service:lifecycle") + ":" + ev.type
          : "systemmonitor:" + (ev.key || "alert");
        try {
          new Notification("Linux System Monitor: " + String(ev.type || "alert").toUpperCase(), {
            body: (ev.key || "system") + " — " + (ev.detail || ev.sample_state || "state changed"),
            tag: tag,
            icon: "./icons/icon-192x192.png",
          });
        } catch {
          // Ignore environments where Notification constructor is restricted.
        }
      }
    }
  }

  /**
   * @brief Render the conditional TLS/X.509 certificates dashboard card only when certificates monitoring is enabled with configured checks.
   * @satisfies PRJ-024 CTN-016 CTN-020 DES-168 REQ-157
   */
  function renderCertificates(modules) {
    const card = byId("certificates-card");
    const tbody = byId("certificates-body");
    if (!card) {
      return;
    }
    const list = Array.isArray(modules) ? modules : [];
    const certMod = list.find((m) => m && m.name === "certificates");
    const checks = certMod && certMod.enabled === true && Array.isArray(certMod.checks) ? certMod.checks : [];

    if (checks.length === 0) {
      if (card.classList) {
        card.classList.add("hidden");
      }
      if (tbody) {
        tbody.textContent = "";
      }
      return;
    }

    if (card.classList) {
      card.classList.remove("hidden");
    }

    let validCount = 0;
    let expiringCount = 0;
    let expiredCount = 0;
    let errorCount = 0;

    if (tbody) {
      tbody.textContent = "";
    }
    for (const chk of checks) {
      const cert = chk && chk.certificate && typeof chk.certificate === "object" ? chk.certificate : null;
      const name =
        (cert && cert.name) ||
        (chk && typeof chk.key === "string" ? chk.key.replace(/^certificates:/, "") : "--");
      const sourceTarget = cert
        ? (cert.source ? cert.source + ": " : "") + (cert.target || "--")
        : "--";
      let status = (cert && cert.status) || "";
      if (!status) {
        if (chk && chk.state === "running") {
          status = "valid";
        } else if (chk && chk.state) {
          status = chk.state;
        } else {
          status = "error";
        }
      }
      if (status === "valid") {
        validCount += 1;
      } else if (status === "expiring") {
        expiringCount += 1;
      } else if (status === "expired") {
        expiredCount += 1;
      } else {
        errorCount += 1;
      }

      const expiresUtc =
        cert && typeof cert.not_after === "string" && cert.not_after
          ? cert.not_after.replace("T", " ").replace(/Z$/, " UTC")
          : "--";
      let daysText = "--";
      if (cert && cert.not_after && typeof cert.days_remaining === "number" && Number.isFinite(cert.days_remaining)) {
        daysText = cert.days_remaining.toFixed(1) + "d";
      } else if (chk && chk.error) {
        daysText = chk.error;
      }

      if (tbody) {
        const tr = document.createElement("tr");
        appendCell(tr, name);
        appendCell(tr, sourceTarget);
        appendPillCell(tr, status, status);
        appendCell(tr, expiresUtc);
        appendCell(tr, daysText);
        tbody.appendChild(tr);
      }
    }

    const summaryParts = [String(validCount) + "/" + String(checks.length) + " valid"];
    if (expiringCount > 0) {
      summaryParts.push(String(expiringCount) + " expiring");
    }
    if (expiredCount > 0) {
      summaryParts.push(String(expiredCount) + " expired");
    }
    if (errorCount > 0) {
      summaryParts.push(String(errorCount) + " error");
    }
    setText("certificates-summary", summaryParts.join(" · "));
  }

  function renderMonitoring(mon) {
    if (!mon || typeof mon !== "object") {
      renderCertificates([]);
      return;
    }
    const activeCount = mon.active_modules != null ? Number(mon.active_modules) : 0;
    setText("monitoring-poll-interval", mon.poll_interval_sec != null ? String(mon.poll_interval_sec) + "s" : "--");
    setText("monitoring-active-modules", String(activeCount));
    setText("monitoring-dropped-samples", String(mon.dropped_samples || 0));
    setText("hero-modules-chip", String(activeCount) + " modules");

    const modules = Array.isArray(mon.modules) ? mon.modules : [];
    renderCertificates(modules);
    let overallHealth = "healthy";
    for (const mod of modules) {
      if (mod.last_error) {
        overallHealth = "error";
        break;
      }
      if (mod.last_sample && mod.last_sample.healthy === false) {
        overallHealth = mod.last_sample.state || "degraded";
        break;
      }
    }
    if (modules.length === 0) {
      overallHealth = "idle";
    }
    setText("hero-health-val", overallHealth);

    const tbody = byId("monitoring-body");
    if (!tbody) {
      return;
    }
    tbody.textContent = "";
    if (modules.length === 0) {
      const tr = document.createElement("tr");
      appendCell(tr, "No monitoring modules registered.");
      tbody.appendChild(tr);
      return;
    }
    for (const mod of modules) {
      const tr = document.createElement("tr");
      const sample = mod.last_sample || null;
      const sampleState = sample ? sample.state || "unknown" : (mod.enabled ? "pending" : "disabled");
      let detail = "-";
      if (mod.last_error) {
        detail = mod.last_error;
      } else if (sample && sample.detail) {
        detail = sample.detail;
      }
      if (sample && Array.isArray(sample.failed_units) && sample.failed_units.length > 0 && !detail.includes(sample.failed_units[0])) {
        detail += " [" + sample.failed_units.join(", ") + "]";
      }

      appendCell(tr, mod.name || "--");
      appendCell(tr, mod.enabled ? "yes" : "no");
      appendPillCell(tr, sampleState, sampleState);
      appendCell(tr, String(mod.check_count || 0) + " / " + String(mod.error_count || 0));
      appendCell(tr, detail);
      appendCell(tr, sample && sample.checked_at ? sample.checked_at : "--");
      tbody.appendChild(tr);

      if (Array.isArray(mod.checks) && mod.checks.length > 0) {
        for (const chk of mod.checks) {
          const subTr = document.createElement("tr");
          if (subTr.classList) {
            subTr.classList.add("monitoring-subrow");
          }
          const chkState = chk && chk.state ? chk.state : "unknown";
          const chkKey = chk && chk.key ? chk.key : (mod.name || "--");
          let chkDetail = "-";
          if (chk && chk.error) {
            chkDetail = chk.error;
          } else if (chk && chk.detail) {
            chkDetail = chk.detail;
          }
          appendCell(subTr, "↳ " + chkKey);
          appendCell(subTr, "");
          appendPillCell(subTr, chkState, chkState);
          appendCell(subTr, chk && chk.duration_ms != null ? String(chk.duration_ms) + "ms" : "--");
          appendCell(subTr, chkDetail);
          appendCell(subTr, chk && chk.checked_at ? chk.checked_at : "--");
          tbody.appendChild(subTr);
        }
      }
    }
  }

  function renderAlerting(alerting) {
    if (!alerting || typeof alerting !== "object") {
      return;
    }
    const activeAlerts = Number(alerting.active_alerts || 0);
    setText("alerting-enabled", alerting.enabled ? "enabled" : "disabled");
    setText("alerting-pushover-status", alerting.pushover_configured ? "configured" : "not configured");
    const wpLabel = alerting.web_push_enabled
      ? "enabled (" + String(alerting.web_push_subscribers || 0) + " subscribed)"
      : "disabled";
    setText("alerting-webpush-status", wpLabel);
    setText("alerting-active-count", String(activeAlerts));
    setText("hero-alerts-val", String(activeAlerts));
    setText(
      "hero-alerts-meta",
      "Alerting: " + (alerting.enabled ? "enabled" : "disabled") + " · " + String(alerting.notifications_last_hour || 0) + "/" + String(alerting.max_notifications_per_hour || 0) + "h"
    );

    const tabBadge = byId("tab-alert-badge");
    if (tabBadge) {
      tabBadge.textContent = String(activeAlerts);
      if (tabBadge.classList) {
        if (activeAlerts > 0) {
          tabBadge.classList.remove("hidden");
        } else {
          tabBadge.classList.add("hidden");
        }
      }
    }

    setText(
      "alerting-rate-usage",
      String(alerting.notifications_last_hour || 0) + " / " + String(alerting.max_notifications_per_hour || 0) + " per hour"
    );
    let lastDelivery = alerting.last_delivery_status || "none";
    if (alerting.last_delivery_error) {
      lastDelivery += " (" + alerting.last_delivery_error + ")";
    }
    setText("alerting-last-delivery", lastDelivery);

    const alertsBody = byId("alerts-body");
    if (alertsBody) {
      alertsBody.textContent = "";
      const alerts = Array.isArray(alerting.alerts) ? alerting.alerts : [];
      if (alerts.length === 0) {
        const tr = document.createElement("tr");
        appendCell(tr, "No evaluated alerts yet.");
        alertsBody.appendChild(tr);
      } else {
        for (const item of alerts) {
          const tr = document.createElement("tr");
          appendCell(tr, item.key || "--");
          appendPillCell(tr, item.state || "ok", item.state || "ok");
          appendCell(tr, item.last_sample_state || "--");
          appendCell(tr, String(item.consecutive_failures || 0) + " / " + String(item.consecutive_recoveries || 0));
          appendCell(tr, item.last_transition_at || "--");
          alertsBody.appendChild(tr);
        }
      }
    }

    const eventsBody = byId("alert-events-body");
    const events = Array.isArray(alerting.recent_events) ? alerting.recent_events : [];
    maybeEmitForegroundFallback(events);
    if (eventsBody) {
      eventsBody.textContent = "";
      if (events.length === 0) {
        const tr = document.createElement("tr");
        appendCell(tr, "No recent alert events.");
        eventsBody.appendChild(tr);
      } else {
        for (const ev of events) {
          const tr = document.createElement("tr");
          appendCell(tr, ev.timestamp || "--");
          appendCell(tr, ev.key || "--");
          appendCell(tr, ev.type || "--");
          const deliveryLabel = ev.channels ? (ev.delivery_status || "--") + " (" + ev.channels + ")" : (ev.delivery_status || "--");
          appendPillCell(tr, deliveryLabel, ev.delivery_status || "pending");
          const msg = ev.reason ? (ev.detail ? ev.reason + " — " + ev.detail : ev.reason) : (ev.detail || "-");
          appendCell(tr, msg);
          eventsBody.appendChild(tr);
        }
      }
    }
  }

  /**
   * @brief Update a meter bar fill width and threshold severity class (ok/warn/err).
   * @satisfies DES-132 REQ-071
   */
  function setBar(id, pct) {
    const el = byId(id);
    if (!el || !el.style) {
      return;
    }
    const clamped = Math.max(0, Math.min(100, Number(pct) || 0));
    el.style.width = clamped.toFixed(1) + "%";
    if (el.classList) {
      el.classList.remove("bar-level-ok");
      el.classList.remove("bar-level-warn");
      el.classList.remove("bar-level-err");
      if (clamped >= 85) {
        el.classList.add("bar-level-err");
      } else if (clamped >= 65) {
        el.classList.add("bar-level-warn");
      } else {
        el.classList.add("bar-level-ok");
      }
    }
  }

  /**
   * @brief Create an SVG child element using the parent SVG namespace without literal external URLs.
   * @satisfies CTN-016 DES-141
   */
  function createSvgEl(svg, tag) {
    if (svg && svg.namespaceURI && typeof document.createElementNS === "function") {
      return document.createElementNS(svg.namespaceURI, tag);
    }
    return document.createElement(tag);
  }

  function clampNumber(value, minVal, maxVal) {
    return Math.max(minVal, Math.min(maxVal, value));
  }

  function pad2(num) {
    return num < 10 ? "0" + String(num) : String(num);
  }

  function formatUtcAxisTime(unixSec, spanSec) {
    const d = new Date(unixSec * 1000);
    const hhmm = pad2(d.getUTCHours()) + ":" + pad2(d.getUTCMinutes());
    if (spanSec > 86400) {
      return pad2(d.getUTCMonth() + 1) + "-" + pad2(d.getUTCDate()) + " " + hhmm;
    }
    if (spanSec <= 600) {
      return hhmm + ":" + pad2(d.getUTCSeconds());
    }
    return hhmm;
  }

  function formatUtcTimestamp(unixSec) {
    const d = new Date(unixSec * 1000);
    return (
      String(d.getUTCFullYear()) +
      "-" +
      pad2(d.getUTCMonth() + 1) +
      "-" +
      pad2(d.getUTCDate()) +
      " " +
      pad2(d.getUTCHours()) +
      ":" +
      pad2(d.getUTCMinutes()) +
      ":" +
      pad2(d.getUTCSeconds()) +
      " UTC"
    );
  }

  function formatUtcShortTime(unixSec) {
    const d = new Date(unixSec * 1000);
    return pad2(d.getUTCHours()) + ":" + pad2(d.getUTCMinutes()) + ":" + pad2(d.getUTCSeconds());
  }

  function formatBucketTimeRange(bucket) {
    if (!bucket) {
      return "--";
    }
    const startSec = Number(bucket.start_unix);
    const endSec = Number(bucket.end_unix);
    if (!Number.isFinite(startSec) || !Number.isFinite(endSec)) {
      return (bucket.start || "--") + " - " + (bucket.end || "--");
    }
    const s = new Date(startSec * 1000);
    const e = new Date(endSec * 1000);
    const sDate = String(s.getUTCFullYear()) + "-" + pad2(s.getUTCMonth() + 1) + "-" + pad2(s.getUTCDate());
    const eDate = String(e.getUTCFullYear()) + "-" + pad2(e.getUTCMonth() + 1) + "-" + pad2(e.getUTCDate());
    const sTime = pad2(s.getUTCHours()) + ":" + pad2(s.getUTCMinutes()) + ":" + pad2(s.getUTCSeconds());
    const eTime = pad2(e.getUTCHours()) + ":" + pad2(e.getUTCMinutes()) + ":" + pad2(e.getUTCSeconds());
    if (sDate === eDate) {
      return sDate + " " + sTime + " - " + eTime + " UTC";
    }
    return sDate + " " + sTime + " - " + eDate + " " + eTime + " UTC";
  }

  function formatKpiPair(summary) {
    if (!summary || !summary.samples || summary.avg == null || summary.max == null) {
      return "--";
    }
    return Number(summary.avg).toFixed(1) + "% / " + Number(summary.max).toFixed(1) + "%";
  }

  function formatBucketMetricLine(label, stats) {
    if (!stats || !stats.count) {
      return label + ": no data";
    }
    return (
      label +
      ": avg " +
      Number(stats.avg).toFixed(1) +
      "% (min " +
      Number(stats.min).toFixed(1) +
      "% - max " +
      Number(stats.max).toFixed(1) +
      "%, n=" +
      String(stats.count) +
      ")"
    );
  }

  function isHistoryZoomed() {
    return historyState.zoomFrom !== null && historyState.zoomTo !== null;
  }

  function buildHistoryUrl() {
    const base = apiPath("/api/v1/monitoring/history");
    const bucketsParam = "buckets=" + encodeURIComponent(String(historyState.buckets));
    if (isHistoryZoomed()) {
      return (
        base +
        "?from=" +
        encodeURIComponent(String(historyState.zoomFrom)) +
        "&to=" +
        encodeURIComponent(String(historyState.zoomTo)) +
        "&" +
        bucketsParam
      );
    }
    return base + "?window=" + encodeURIComponent(historyState.selectedWindow) + "&" + bucketsParam;
  }

  /**
   * @brief Synchronize window buttons, pan/zoom controls, touch select toggle, and range badge.
   * @satisfies REQ-115 REQ-117
   */
  function updateHistoryControlsUI() {
    for (const win of HISTORY_WINDOWS) {
      const btn = byId("history-win-" + win);
      if (!btn) {
        continue;
      }
      const isSelected = !isHistoryZoomed() && win === historyState.selectedWindow;
      if (btn.classList) {
        if (isSelected) {
          btn.classList.add("active");
        } else {
          btn.classList.remove("active");
        }
      }
      if (typeof btn.setAttribute === "function") {
        btn.setAttribute("aria-pressed", isSelected ? "true" : "false");
      }
    }

    const zoomed = isHistoryZoomed();
    const resetBtn = byId("history-zoom-reset");
    if (resetBtn) {
      resetBtn.disabled = !zoomed;
    }
    const panLeftBtn = byId("history-pan-left");
    if (panLeftBtn) {
      panLeftBtn.disabled = !zoomed;
    }
    const panRightBtn = byId("history-pan-right");
    if (panRightBtn) {
      panRightBtn.disabled = !zoomed;
    }

    const modeBtn = byId("history-zoom-mode");
    if (modeBtn) {
      if (modeBtn.classList) {
        if (historyState.touchZoomMode) {
          modeBtn.classList.add("active");
        } else {
          modeBtn.classList.remove("active");
        }
      }
      if (typeof modeBtn.setAttribute === "function") {
        modeBtn.setAttribute("aria-pressed", historyState.touchZoomMode ? "true" : "false");
      }
    }
    const svg = byId("history-chart");
    if (svg && svg.classList) {
      if (historyState.touchZoomMode) {
        svg.classList.add("touch-zoom-mode");
      } else {
        svg.classList.remove("touch-zoom-mode");
      }
    }

    if (zoomed) {
      setText(
        "history-range-label",
        "Zoomed: " + formatUtcTimestamp(historyState.zoomFrom) + " - " + formatUtcTimestamp(historyState.zoomTo)
      );
    } else {
      setText("history-range-label", "Last " + historyState.selectedWindow);
    }
  }

  function hideBucketTooltip() {
    if (
      historyState.hoveredIndex >= 0 &&
      historyState.hoveredIndex < historyState.bucketBgEls.length &&
      historyState.bucketBgEls[historyState.hoveredIndex] &&
      historyState.bucketBgEls[historyState.hoveredIndex].classList
    ) {
      historyState.bucketBgEls[historyState.hoveredIndex].classList.remove("active");
    }
    historyState.hoveredIndex = -1;

    if (historyState.crosshairEl && historyState.crosshairEl.classList) {
      historyState.crosshairEl.classList.add("hidden");
    }
    const tooltip = byId("history-tooltip");
    if (tooltip && tooltip.classList) {
      tooltip.classList.add("hidden");
    }
  }

  /**
   * @brief Highlight an inspected bucket, position the crosshair, and populate the bounded hover tooltip.
   * @satisfies REQ-116
   */
  function showBucketTooltip(bucketIdx) {
    const data = historyState.data;
    if (!data || !Array.isArray(data.buckets) || data.buckets.length === 0) {
      hideBucketTooltip();
      return;
    }
    const idx = clampNumber(bucketIdx, 0, data.buckets.length - 1);
    const bucket = data.buckets[idx];

    if (
      historyState.hoveredIndex >= 0 &&
      historyState.hoveredIndex !== idx &&
      historyState.hoveredIndex < historyState.bucketBgEls.length &&
      historyState.bucketBgEls[historyState.hoveredIndex] &&
      historyState.bucketBgEls[historyState.hoveredIndex].classList
    ) {
      historyState.bucketBgEls[historyState.hoveredIndex].classList.remove("active");
    }
    historyState.hoveredIndex = idx;
    if (historyState.bucketBgEls[idx] && historyState.bucketBgEls[idx].classList) {
      historyState.bucketBgEls[idx].classList.add("active");
    }

    const slotWidth = CHART_PLOT_WIDTH / data.buckets.length;
    const centerX = CHART_PAD_LEFT + (idx + 0.5) * slotWidth;
    if (historyState.crosshairEl) {
      historyState.crosshairEl.setAttribute("x1", centerX.toFixed(2));
      historyState.crosshairEl.setAttribute("x2", centerX.toFixed(2));
      if (historyState.crosshairEl.classList) {
        historyState.crosshairEl.classList.remove("hidden");
      }
    }

    const tooltip = byId("history-tooltip");
    if (!tooltip) {
      return;
    }
    tooltip.textContent = "";
    if (Array.isArray(tooltip.children)) {
      tooltip.children.length = 0;
    }

    const timeRow = document.createElement("div");
    timeRow.className = "history-tooltip-time";
    timeRow.textContent = formatBucketTimeRange(bucket);
    tooltip.appendChild(timeRow);

    const cpuRow = document.createElement("div");
    cpuRow.className = "history-tooltip-row";
    cpuRow.textContent = formatBucketMetricLine("CPU", bucket.cpu);
    tooltip.appendChild(cpuRow);

    const memRow = document.createElement("div");
    memRow.className = "history-tooltip-row";
    memRow.textContent = formatBucketMetricLine("Memory", bucket.memory);
    tooltip.appendChild(memRow);

    const swapRow = document.createElement("div");
    swapRow.className = "history-tooltip-row";
    swapRow.textContent = formatBucketMetricLine("Swap", bucket.swap);
    tooltip.appendChild(swapRow);

    if (typeof tooltip.setAttribute === "function") {
      tooltip.setAttribute("data-bucket-index", String(idx));
    }

    const ratio = (idx + 0.5) / data.buckets.length;
    const pct = clampNumber((centerX / CHART_WIDTH) * 100, 3, 97);
    if (tooltip.style) {
      tooltip.style.left = pct.toFixed(1) + "%";
    }
    if (tooltip.classList) {
      if (ratio > 0.6) {
        tooltip.classList.add("tooltip-flip");
      } else {
        tooltip.classList.remove("tooltip-flip");
      }
      tooltip.classList.remove("hidden");
    }
  }

  /**
   * @brief Render rounded grouped CPU, memory, and swap histogram bars, 0%-100% grid, axes, KPIs, and empty state.
   * @satisfies PRJ-018 DES-141 REQ-114
   */
  function renderHistoryChart(data) {
    historyState.data = data;
    historyState.bucketBgEls = [];
    historyState.crosshairEl = null;
    historyState.brushEl = null;
    historyState.hoveredIndex = -1;

    const summary = (data && data.summary) || {};
    const rawCounts = (data && data.raw_counts) || { cpu: 0, memory: 0, swap: 0 };
    setText("history-cpu-kpi", formatKpiPair(summary.cpu));
    setText("history-mem-kpi", formatKpiPair(summary.memory));
    setText("history-swap-kpi", formatKpiPair(summary.swap));
    setText(
      "history-samples-kpi",
      String(rawCounts.cpu || 0) + " / " + String(rawCounts.memory || 0) + " / " + String(rawCounts.swap || 0)
    );
    setText(
      "history-bucket-kpi",
      data && typeof data.bucket_width_sec === "number" ? formatDuration(data.bucket_width_sec) : "--"
    );

    const svg = byId("history-chart");
    const emptyEl = byId("history-empty");
    const tooltip = byId("history-tooltip");
    if (tooltip && tooltip.classList) {
      tooltip.classList.add("hidden");
    }
    hideBrushPreview();

    if (!svg) {
      return;
    }
    svg.textContent = "";
    if (Array.isArray(svg.children)) {
      svg.children.length = 0;
    }

    const buckets = data && Array.isArray(data.buckets) ? data.buckets : [];
    const hasSamples =
      (Number(rawCounts.cpu) || 0) > 0 ||
      (Number(rawCounts.memory) || 0) > 0 ||
      (Number(rawCounts.swap) || 0) > 0;
    if (emptyEl && emptyEl.classList) {
      if (hasSamples && buckets.length > 0) {
        emptyEl.classList.add("hidden");
      } else {
        emptyEl.classList.remove("hidden");
      }
    }

    // Horizontal 0%-100% gridlines and Y-axis labels.
    const yTicks = [0, 25, 50, 75, 100];
    for (const pct of yTicks) {
      const y = CHART_PAD_TOP + CHART_PLOT_HEIGHT - (pct / 100) * CHART_PLOT_HEIGHT;
      const line = createSvgEl(svg, "line");
      line.setAttribute("class", "history-grid-line");
      line.setAttribute("x1", String(CHART_PAD_LEFT));
      line.setAttribute("x2", String(CHART_PAD_LEFT + CHART_PLOT_WIDTH));
      line.setAttribute("y1", y.toFixed(2));
      line.setAttribute("y2", y.toFixed(2));
      svg.appendChild(line);

      const label = createSvgEl(svg, "text");
      label.setAttribute("class", "history-axis-label");
      label.setAttribute("x", String(CHART_PAD_LEFT - 6));
      label.setAttribute("y", (y + 4).toFixed(2));
      label.setAttribute("text-anchor", "end");
      label.textContent = String(pct) + "%";
      svg.appendChild(label);
    }

    // X-axis time labels across [from_unix, to_unix].
    const fromUnix = data && typeof data.from_unix === "number" ? data.from_unix : 0;
    const toUnix = data && typeof data.to_unix === "number" ? data.to_unix : 0;
    const spanSec = Math.max(1, toUnix - fromUnix);
    if (fromUnix > 0 && toUnix > fromUnix) {
      const xTickCount = 5;
      for (let t = 0; t < xTickCount; t += 1) {
        const frac = t / (xTickCount - 1);
        const tickUnix = Math.round(fromUnix + frac * spanSec);
        const x = CHART_PAD_LEFT + frac * CHART_PLOT_WIDTH;
        const label = createSvgEl(svg, "text");
        label.setAttribute("class", "history-axis-label");
        label.setAttribute("x", x.toFixed(2));
        label.setAttribute("y", String(CHART_HEIGHT - 12));
        label.setAttribute("text-anchor", t === 0 ? "start" : t === xTickCount - 1 ? "end" : "middle");
        label.textContent = formatUtcAxisTime(tickUnix, spanSec);
        svg.appendChild(label);
      }
    }

    // Grouped CPU, Memory, and Swap histogram bars per bucket with rounded tops.
    if (buckets.length > 0) {
      const slotWidth = CHART_PLOT_WIDTH / buckets.length;
      const groupPad = Math.min(2.5, slotWidth * 0.12);
      const innerWidth = Math.max(3, slotWidth - groupPad * 2);
      const barGap = innerWidth >= 8 ? 1 : 0;
      const barWidth = Math.max(1, (innerWidth - barGap * 2) / 3);
      const barRadius = Math.min(2.5, barWidth / 2).toFixed(2);

      for (let i = 0; i < buckets.length; i += 1) {
        const bucket = buckets[i];
        const slotX = CHART_PAD_LEFT + i * slotWidth;

        const bg = createSvgEl(svg, "rect");
        bg.setAttribute("class", "history-bucket-bg");
        bg.setAttribute("data-bucket-index", String(i));
        bg.setAttribute("x", slotX.toFixed(2));
        bg.setAttribute("y", String(CHART_PAD_TOP));
        bg.setAttribute("width", slotWidth.toFixed(2));
        bg.setAttribute("height", String(CHART_PLOT_HEIGHT));
        svg.appendChild(bg);
        historyState.bucketBgEls.push(bg);

        if (bucket.cpu && typeof bucket.cpu.avg === "number" && Number.isFinite(bucket.cpu.avg)) {
          const pct = clampNumber(bucket.cpu.avg, 0, 100);
          const barH = Math.max(pct > 0 ? 1.5 : 0, (pct / 100) * CHART_PLOT_HEIGHT);
          const barY = CHART_PAD_TOP + CHART_PLOT_HEIGHT - barH;
          const bar = createSvgEl(svg, "rect");
          bar.setAttribute("class", "history-bar history-bar-cpu");
          bar.setAttribute("data-series", "cpu");
          bar.setAttribute("data-bucket-index", String(i));
          bar.setAttribute("x", (slotX + groupPad).toFixed(2));
          bar.setAttribute("y", barY.toFixed(2));
          bar.setAttribute("width", barWidth.toFixed(2));
          bar.setAttribute("height", barH.toFixed(2));
          bar.setAttribute("rx", barRadius);
          svg.appendChild(bar);
        }

        if (bucket.memory && typeof bucket.memory.avg === "number" && Number.isFinite(bucket.memory.avg)) {
          const pct = clampNumber(bucket.memory.avg, 0, 100);
          const barH = Math.max(pct > 0 ? 1.5 : 0, (pct / 100) * CHART_PLOT_HEIGHT);
          const barY = CHART_PAD_TOP + CHART_PLOT_HEIGHT - barH;
          const bar = createSvgEl(svg, "rect");
          bar.setAttribute("class", "history-bar history-bar-mem");
          bar.setAttribute("data-series", "memory");
          bar.setAttribute("data-bucket-index", String(i));
          bar.setAttribute("x", (slotX + groupPad + barWidth + barGap).toFixed(2));
          bar.setAttribute("y", barY.toFixed(2));
          bar.setAttribute("width", barWidth.toFixed(2));
          bar.setAttribute("height", barH.toFixed(2));
          bar.setAttribute("rx", barRadius);
          svg.appendChild(bar);
        }

        if (bucket.swap && typeof bucket.swap.avg === "number" && Number.isFinite(bucket.swap.avg)) {
          const pct = clampNumber(bucket.swap.avg, 0, 100);
          const barH = Math.max(pct > 0 ? 1.5 : 0, (pct / 100) * CHART_PLOT_HEIGHT);
          const barY = CHART_PAD_TOP + CHART_PLOT_HEIGHT - barH;
          const bar = createSvgEl(svg, "rect");
          bar.setAttribute("class", "history-bar history-bar-swap");
          bar.setAttribute("data-series", "swap");
          bar.setAttribute("data-bucket-index", String(i));
          bar.setAttribute("x", (slotX + groupPad + (barWidth + barGap) * 2).toFixed(2));
          bar.setAttribute("y", barY.toFixed(2));
          bar.setAttribute("width", barWidth.toFixed(2));
          bar.setAttribute("height", barH.toFixed(2));
          bar.setAttribute("rx", barRadius);
          svg.appendChild(bar);
        }
      }
    }

    const crosshair = createSvgEl(svg, "line");
    crosshair.setAttribute("id", "history-crosshair");
    crosshair.setAttribute("class", "history-crosshair hidden");
    if (crosshair.classList) {
      crosshair.classList.add("hidden");
    }
    crosshair.setAttribute("y1", String(CHART_PAD_TOP));
    crosshair.setAttribute("y2", String(CHART_PAD_TOP + CHART_PLOT_HEIGHT));
    svg.appendChild(crosshair);
    historyState.crosshairEl = crosshair;

    const brush = createSvgEl(svg, "rect");
    brush.setAttribute("id", "history-brush");
    brush.setAttribute("class", "history-brush hidden");
    if (brush.classList) {
      brush.classList.add("hidden");
    }
    brush.setAttribute("y", String(CHART_PAD_TOP));
    brush.setAttribute("height", String(CHART_PLOT_HEIGHT));
    svg.appendChild(brush);
    historyState.brushEl = brush;
  }

  /**
   * @brief Fetch aggregated CPU, memory, and swap history from /api/v1/monitoring/history with stale-response protection.
   * @satisfies PRJ-018 REQ-115 REQ-117
   */
  async function fetchHistory() {
    const reqId = historyState.requestSeq + 1;
    historyState.requestSeq = reqId;
    historyState.lastFetchMs = Date.now();
    const url = buildHistoryUrl();
    try {
      const resp = await fetch(url, { credentials: "same-origin", cache: "no-store" });
      if (reqId !== historyState.requestSeq) {
        return;
      }
      if (isAuthStatus(resp.status)) {
        showAuthBanner(resp.status);
        return;
      }
      if (!resp.ok) {
        throw new Error("HTTP " + resp.status);
      }
      const payload = await resp.json();
      if (reqId !== historyState.requestSeq) {
        return;
      }
      renderHistoryChart(payload);
      setText("history-status", "");
    } catch (err) {
      if (reqId !== historyState.requestSeq) {
        return;
      }
      setText("history-status", "History unavailable (" + url + "): " + err.message);
    }
  }

  function eventToSvgX(evt, svg) {
    let clientX = 0;
    if (evt && evt.touches && evt.touches.length > 0 && typeof evt.touches[0].clientX === "number") {
      clientX = evt.touches[0].clientX;
    } else if (evt && evt.changedTouches && evt.changedTouches.length > 0 && typeof evt.changedTouches[0].clientX === "number") {
      clientX = evt.changedTouches[0].clientX;
    } else if (evt && typeof evt.clientX === "number") {
      clientX = evt.clientX;
    }
    let rect = { left: 0, width: CHART_WIDTH };
    if (svg && typeof svg.getBoundingClientRect === "function") {
      const measured = svg.getBoundingClientRect();
      if (measured && measured.width > 0) {
        rect = measured;
      }
    }
    const relX = (clientX - rect.left) / rect.width;
    return clampNumber(relX * CHART_WIDTH, CHART_PAD_LEFT, CHART_PAD_LEFT + CHART_PLOT_WIDTH);
  }

  function svgXToBucketIndex(svgX) {
    const data = historyState.data;
    if (!data || !Array.isArray(data.buckets) || data.buckets.length === 0) {
      return -1;
    }
    const ratio = clampNumber((svgX - CHART_PAD_LEFT) / CHART_PLOT_WIDTH, 0, 0.999999);
    return Math.floor(ratio * data.buckets.length);
  }

  function updateBrushPreview(x1, x2) {
    const preview = byId("history-brush-preview");
    const data = historyState.data;
    if (!preview || !data || typeof data.from_unix !== "number" || typeof data.to_unix !== "number") {
      return;
    }
    if (x2 - x1 < 4) {
      hideBrushPreview();
      return;
    }
    const baseFrom = isHistoryZoomed() ? historyState.zoomFrom : data.from_unix;
    const baseTo = isHistoryZoomed() ? historyState.zoomTo : data.to_unix;
    const span = Math.max(1, baseTo - baseFrom);
    const r1 = clampNumber((x1 - CHART_PAD_LEFT) / CHART_PLOT_WIDTH, 0, 1);
    const r2 = clampNumber((x2 - CHART_PAD_LEFT) / CHART_PLOT_WIDTH, 0, 1);
    const selFrom = Math.floor(baseFrom + r1 * span);
    const selTo = Math.ceil(baseFrom + r2 * span);
    const selSpan = Math.max(1, selTo - selFrom);
    preview.textContent =
      formatUtcShortTime(selFrom) + " - " + formatUtcShortTime(selTo) + " UTC (" + formatDuration(selSpan) + ")";
    if (preview.classList) {
      preview.classList.remove("hidden");
    }
  }

  function hideBrushPreview() {
    const preview = byId("history-brush-preview");
    if (preview && preview.classList) {
      preview.classList.add("hidden");
    }
  }

  function updateBrushRect() {
    const brush = historyState.brushEl;
    const x1 = Math.min(historyState.dragStartX, historyState.dragCurrentX);
    const x2 = Math.max(historyState.dragStartX, historyState.dragCurrentX);
    if (brush) {
      brush.setAttribute("x", x1.toFixed(2));
      brush.setAttribute("width", Math.max(1, x2 - x1).toFixed(2));
      if (brush.classList) {
        brush.classList.remove("hidden");
      }
    }
    updateBrushPreview(x1, x2);
  }

  function hideBrushRect() {
    if (historyState.brushEl && historyState.brushEl.classList) {
      historyState.brushEl.classList.add("hidden");
    }
    hideBrushPreview();
  }

  /**
   * @brief Compute the zoom anchor ratio using the currently inspected bucket when active, else center (0.5).
   * @satisfies REQ-117
   */
  function getZoomAnchorRatio() {
    const data = historyState.data;
    if (
      historyState.hoveredIndex >= 0 &&
      data &&
      Array.isArray(data.buckets) &&
      data.buckets.length > 0
    ) {
      return clampNumber((historyState.hoveredIndex + 0.5) / data.buckets.length, 0, 1);
    }
    return 0.5;
  }

  /**
   * @brief Apply a zoomed [fromUnix, toUnix] range and re-query the backend for finer bucket resolution.
   * @satisfies REQ-117
   */
  async function applyZoomRange(rawFromUnix, rawToUnix) {
    let fromSec = Math.floor(rawFromUnix);
    let toSec = Math.ceil(rawToUnix);
    if (!Number.isFinite(fromSec) || !Number.isFinite(toSec)) {
      return;
    }
    if (toSec <= fromSec) {
      toSec = fromSec + HISTORY_MIN_ZOOM_SPAN_SEC;
    }
    let span = toSec - fromSec;
    if (span < HISTORY_MIN_ZOOM_SPAN_SEC) {
      const mid = Math.floor((fromSec + toSec) / 2);
      fromSec = Math.max(0, mid - Math.floor(HISTORY_MIN_ZOOM_SPAN_SEC / 2));
      toSec = fromSec + HISTORY_MIN_ZOOM_SPAN_SEC;
    } else if (span > HISTORY_MAX_ZOOM_SPAN_SEC) {
      const mid = Math.floor((fromSec + toSec) / 2);
      fromSec = Math.max(0, mid - Math.floor(HISTORY_MAX_ZOOM_SPAN_SEC / 2));
      toSec = fromSec + HISTORY_MAX_ZOOM_SPAN_SEC;
    }
    if (fromSec < 0) {
      toSec -= fromSec;
      fromSec = 0;
    }
    historyState.zoomFrom = fromSec;
    historyState.zoomTo = toSec;
    updateHistoryControlsUI();
    await fetchHistory();
  }

  /**
   * @brief Zoom in or out around an anchor ratio in [0, 1] of the active time range.
   * @satisfies REQ-117
   */
  async function zoomByFactor(factor, anchorRatio) {
    const data = historyState.data;
    if (!data || typeof data.from_unix !== "number" || typeof data.to_unix !== "number") {
      return;
    }
    const currentFrom = isHistoryZoomed() ? historyState.zoomFrom : data.from_unix;
    const currentTo = isHistoryZoomed() ? historyState.zoomTo : data.to_unix;
    const currentSpan = Math.max(1, currentTo - currentFrom);
    const ratio = clampNumber(anchorRatio, 0, 1);
    const anchor = currentFrom + ratio * currentSpan;
    const targetSpan = clampNumber(
      Math.round(currentSpan * factor),
      HISTORY_MIN_ZOOM_SPAN_SEC,
      HISTORY_MAX_ZOOM_SPAN_SEC
    );
    const nextFrom = Math.max(0, Math.round(anchor - ratio * targetSpan));
    const nextTo = nextFrom + targetSpan;
    await applyZoomRange(nextFrom, nextTo);
  }

  /**
   * @brief Pan the active zoomed time range horizontally by a signed fraction of its span.
   * @satisfies REQ-117
   */
  async function panHistoryByRatio(deltaRatio) {
    if (!isHistoryZoomed()) {
      return;
    }
    const span = Math.max(HISTORY_MIN_ZOOM_SPAN_SEC, historyState.zoomTo - historyState.zoomFrom);
    const shift = Math.round(span * deltaRatio);
    if (shift === 0) {
      return;
    }
    const nextFrom = Math.max(0, historyState.zoomFrom + shift);
    const nextTo = nextFrom + span;
    await applyZoomRange(nextFrom, nextTo);
  }

  async function resetHistoryZoom() {
    if (!isHistoryZoomed()) {
      return;
    }
    historyState.zoomFrom = null;
    historyState.zoomTo = null;
    updateHistoryControlsUI();
    await fetchHistory();
  }

  async function selectHistoryWindow(win) {
    if (!HISTORY_WINDOWS.includes(win)) {
      return;
    }
    historyState.selectedWindow = win;
    historyState.zoomFrom = null;
    historyState.zoomTo = null;
    updateHistoryControlsUI();
    await fetchHistory();
  }

  function touchDistance(t0, t1) {
    const dx = (t1.clientX || 0) - (t0.clientX || 0);
    const dy = (t1.clientY || 0) - (t0.clientY || 0);
    return Math.sqrt(dx * dx + dy * dy);
  }

  /**
   * @brief Wire time-window selectors, pan/zoom toolbar, drag-brush with preview, wheel zoom, 2-finger pinch, swipe-pan, and hover/tap inspection.
   * @satisfies DES-141 DES-142 REQ-115 REQ-116 REQ-117
   */
  function initHistoryControls() {
    updateHistoryControlsUI();

    for (const win of HISTORY_WINDOWS) {
      const btn = byId("history-win-" + win);
      if (btn && typeof btn.addEventListener === "function") {
        btn.addEventListener("click", () => selectHistoryWindow(win));
      }
    }

    const panLeftBtn = byId("history-pan-left");
    if (panLeftBtn && typeof panLeftBtn.addEventListener === "function") {
      panLeftBtn.addEventListener("click", () => panHistoryByRatio(-0.35));
    }
    const panRightBtn = byId("history-pan-right");
    if (panRightBtn && typeof panRightBtn.addEventListener === "function") {
      panRightBtn.addEventListener("click", () => panHistoryByRatio(0.35));
    }
    const zoomInBtn = byId("history-zoom-in");
    if (zoomInBtn && typeof zoomInBtn.addEventListener === "function") {
      zoomInBtn.addEventListener("click", () => zoomByFactor(0.5, getZoomAnchorRatio()));
    }
    const zoomOutBtn = byId("history-zoom-out");
    if (zoomOutBtn && typeof zoomOutBtn.addEventListener === "function") {
      zoomOutBtn.addEventListener("click", () => zoomByFactor(2.0, getZoomAnchorRatio()));
    }
    const zoomModeBtn = byId("history-zoom-mode");
    if (zoomModeBtn && typeof zoomModeBtn.addEventListener === "function") {
      zoomModeBtn.addEventListener("click", () => {
        historyState.touchZoomMode = !historyState.touchZoomMode;
        updateHistoryControlsUI();
      });
    }
    const zoomResetBtn = byId("history-zoom-reset");
    if (zoomResetBtn && typeof zoomResetBtn.addEventListener === "function") {
      zoomResetBtn.addEventListener("click", () => resetHistoryZoom());
    }

    const svg = byId("history-chart");
    if (!svg || typeof svg.addEventListener !== "function") {
      return;
    }

    const finishDrag = async (evt) => {
      if (!historyState.dragging) {
        return;
      }
      if (evt) {
        historyState.dragCurrentX = eventToSvgX(evt, svg);
      }
      historyState.dragging = false;
      hideBrushRect();
      const x1 = Math.min(historyState.dragStartX, historyState.dragCurrentX);
      const x2 = Math.max(historyState.dragStartX, historyState.dragCurrentX);
      if (x2 - x1 < 8) {
        return;
      }
      const data = historyState.data;
      if (!data || typeof data.from_unix !== "number" || typeof data.to_unix !== "number") {
        return;
      }
      historyState.suppressNextClick = true;
      const baseFrom = isHistoryZoomed() ? historyState.zoomFrom : data.from_unix;
      const baseTo = isHistoryZoomed() ? historyState.zoomTo : data.to_unix;
      const span = Math.max(1, baseTo - baseFrom);
      const r1 = clampNumber((x1 - CHART_PAD_LEFT) / CHART_PLOT_WIDTH, 0, 1);
      const r2 = clampNumber((x2 - CHART_PAD_LEFT) / CHART_PLOT_WIDTH, 0, 1);
      await applyZoomRange(baseFrom + r1 * span, baseFrom + r2 * span);
    };

    svg.addEventListener("mousedown", (evt) => {
      if (evt && typeof evt.button === "number" && evt.button !== 0) {
        return;
      }
      if (evt && typeof evt.preventDefault === "function") {
        evt.preventDefault();
      }
      const x = eventToSvgX(evt, svg);
      historyState.dragging = true;
      historyState.dragStartX = x;
      historyState.dragCurrentX = x;
      hideBucketTooltip();
      updateBrushRect();
    });

    svg.addEventListener("mousemove", (evt) => {
      const x = eventToSvgX(evt, svg);
      if (historyState.dragging) {
        historyState.dragCurrentX = x;
        updateBrushRect();
        return;
      }
      const idx = svgXToBucketIndex(x);
      if (idx >= 0) {
        showBucketTooltip(idx);
      }
    });

    svg.addEventListener("mouseup", (evt) => finishDrag(evt));

    svg.addEventListener("mouseleave", () => {
      if (!historyState.dragging) {
        hideBucketTooltip();
      }
    });

    svg.addEventListener("click", (evt) => {
      if (historyState.suppressNextClick) {
        historyState.suppressNextClick = false;
        return;
      }
      const idx = svgXToBucketIndex(eventToSvgX(evt, svg));
      if (idx >= 0) {
        showBucketTooltip(idx);
      }
    });

    svg.addEventListener("touchstart", (evt) => {
      const touches = evt && evt.touches ? evt.touches : [];
      if (touches.length === 2) {
        if (evt && typeof evt.preventDefault === "function") {
          evt.preventDefault();
        }
        historyState.pinchActive = true;
        historyState.dragging = false;
        historyState.touchPanActive = false;
        historyState.pinchStartDist = touchDistance(touches[0], touches[1]);
        historyState.pinchLastDist = historyState.pinchStartDist;
        const midX = eventToSvgX({ clientX: ((touches[0].clientX || 0) + (touches[1].clientX || 0)) / 2 }, svg);
        historyState.pinchMidRatio = clampNumber((midX - CHART_PAD_LEFT) / CHART_PLOT_WIDTH, 0, 1);
        hideBucketTooltip();
        hideBrushRect();
        return;
      }
      if (touches.length === 1) {
        const x = eventToSvgX(evt, svg);
        if (historyState.touchZoomMode) {
          if (evt && typeof evt.preventDefault === "function") {
            evt.preventDefault();
          }
          historyState.dragging = true;
          historyState.dragStartX = x;
          historyState.dragCurrentX = x;
          hideBucketTooltip();
          updateBrushRect();
          return;
        }
        historyState.touchStartX = touches[0].clientX || 0;
        historyState.touchStartY = touches[0].clientY || 0;
        historyState.touchLastX = historyState.touchStartX;
        historyState.touchPanActive = false;
        const idx = svgXToBucketIndex(x);
        if (idx >= 0) {
          showBucketTooltip(idx);
        }
      }
    });

    svg.addEventListener("touchmove", (evt) => {
      const touches = evt && evt.touches ? evt.touches : [];
      if (historyState.pinchActive && touches.length === 2) {
        if (evt && typeof evt.preventDefault === "function") {
          evt.preventDefault();
        }
        historyState.pinchLastDist = touchDistance(touches[0], touches[1]);
        return;
      }
      if (historyState.dragging && touches.length >= 1) {
        if (evt && typeof evt.preventDefault === "function") {
          evt.preventDefault();
        }
        historyState.dragCurrentX = eventToSvgX(evt, svg);
        updateBrushRect();
        return;
      }
      if (isHistoryZoomed() && touches.length === 1) {
        const curX = touches[0].clientX || 0;
        const curY = touches[0].clientY || 0;
        const dx = curX - historyState.touchStartX;
        const dy = curY - historyState.touchStartY;
        if (Math.abs(dx) > 12 && Math.abs(dx) > Math.abs(dy)) {
          if (evt && typeof evt.preventDefault === "function") {
            evt.preventDefault();
          }
          historyState.touchPanActive = true;
          historyState.touchLastX = curX;
        }
      }
    });

    svg.addEventListener("touchend", async (evt) => {
      if (historyState.pinchActive) {
        historyState.pinchActive = false;
        if (historyState.pinchStartDist > 10 && historyState.pinchLastDist > 10) {
          const scale = clampNumber(historyState.pinchStartDist / historyState.pinchLastDist, 0.2, 4.0);
          if (Math.abs(scale - 1) > 0.08) {
            await zoomByFactor(scale, historyState.pinchMidRatio);
          }
        }
        return;
      }
      if (historyState.dragging) {
        await finishDrag(evt);
        if (historyState.touchZoomMode) {
          historyState.touchZoomMode = false;
          updateHistoryControlsUI();
        }
        return;
      }
      if (historyState.touchPanActive) {
        historyState.touchPanActive = false;
        const dx = historyState.touchLastX - historyState.touchStartX;
        let widthPx = CHART_PLOT_WIDTH;
        if (typeof svg.getBoundingClientRect === "function") {
          const rect = svg.getBoundingClientRect();
          if (rect && rect.width > 0) {
            widthPx = rect.width * (CHART_PLOT_WIDTH / CHART_WIDTH);
          }
        }
        if (Math.abs(dx) >= 12 && widthPx > 0) {
          await panHistoryByRatio(-dx / widthPx);
        }
      }
    });

    svg.addEventListener("dblclick", () => resetHistoryZoom());

    svg.addEventListener("wheel", (evt) => {
      if (evt && typeof evt.preventDefault === "function") {
        evt.preventDefault();
      }
      const x = eventToSvgX(evt, svg);
      const ratio = clampNumber((x - CHART_PAD_LEFT) / CHART_PLOT_WIDTH, 0, 1);
      const deltaY = evt && typeof evt.deltaY === "number" ? evt.deltaY : 0;
      if (deltaY === 0) {
        return;
      }
      return zoomByFactor(deltaY < 0 ? 0.5 : 2.0, ratio);
    });

    if (typeof document.addEventListener === "function") {
      document.addEventListener("mouseup", (evt) => finishDrag(evt));
    }
  }

  function renderStatus(data) {
    const app = data.application || {};
    setText("app-version", "v" + (app.version || "--"));
    setText("app-program", app.program || "--");
    setText("app-pid", app.pid != null ? String(app.pid) : "--");
    setText("app-pid-file", app.pid_file || "--");
    setText("app-uptime", formatDuration(app.uptime_seconds));
    setText("app-reloads", String(app.reload_count || 0));
    setText("app-soft-restarts", String(app.soft_restart_count || 0));
    setText("app-listen-addr", app.listen_address || app.http_address || app.rest_address || "--");
    setText("app-routes", "UI: / | REST: /api/v1/*");

    const threads = Array.isArray(data.threads) ? data.threads : [];
    const runningWorkers = threads.filter((w) => w && w.state === "running").length;
    setText("hero-workers-chip", String(runningWorkers) + "/" + String(threads.length) + " workers");

    const tbody = byId("threads-body");
    if (tbody) {
      tbody.textContent = "";
      for (const worker of threads) {
        const tr = document.createElement("tr");

        const tdId = document.createElement("td");
        tdId.textContent = worker.id || "--";
        tr.appendChild(tdId);

        const tdName = document.createElement("td");
        tdName.textContent = worker.name || "--";
        tr.appendChild(tdName);

        const tdMod = document.createElement("td");
        tdMod.textContent = worker.implemented ? "active" : "future stub";
        tr.appendChild(tdMod);

        const tdState = document.createElement("td");
        const badge = document.createElement("span");
        badge.className = stateClass(worker.state);
        badge.textContent = worker.state || "unknown";
        tdState.appendChild(badge);
        tr.appendChild(tdState);

        const tdRestarts = document.createElement("td");
        tdRestarts.textContent = String(worker.restarts || 0);
        tr.appendChild(tdRestarts);

        const tdDetail = document.createElement("td");
        tdDetail.textContent = worker.last_error || worker.detail || "-";
        tr.appendChild(tdDetail);

        tbody.appendChild(tr);
      }
    }

    const sys = data.system || {};
    const load = sys.load || {};
    const cpu = sys.cpu || {};
    const mem = sys.memory || {};

    const loadText = [load.load1, load.load5, load.load15]
      .map((v) => (typeof v === "number" ? v.toFixed(2) : "--"))
      .join(" / ");
    setText("sys-hostname", sys.hostname || "--");
    setText("sys-cores", cpu.cores != null ? String(cpu.cores) : "--");
    setText("sys-load", loadText);
    setText("sys-uptime", formatDuration(sys.uptime_seconds));

    setText("hero-cpu-cores", cpu.cores != null ? String(cpu.cores) + " cores" : "-- cores");
    setText("hero-cpu-meta", "Load: " + loadText);
    setText("hero-host-meta", "Host: " + (sys.hostname || "--") + " · up " + formatDuration(sys.uptime_seconds));

    const cpuPct = typeof cpu.usage_percent === "number" ? cpu.usage_percent : 0;
    setText("cpu-summary", cpuPct.toFixed(1) + "%");
    setText("hero-cpu-val", cpuPct.toFixed(1) + "%");
    setBar("cpu-bar", cpuPct);
    setText(
      "cpu-breakdown",
      "user " + (cpu.user_percent || 0).toFixed(1) +
      "% | system " + (cpu.system_percent || 0).toFixed(1) +
      "% | idle " + (cpu.idle_percent || 0).toFixed(1) + "%"
    );

    const memPct = typeof mem.used_percent === "number" ? mem.used_percent : 0;
    setText("mem-summary", memPct.toFixed(1) + "%");
    setText("hero-mem-val", memPct.toFixed(1) + "%");
    setText("hero-mem-meta", formatBytes(mem.used_bytes) + " / " + formatBytes(mem.total_bytes));
    setBar("mem-bar", memPct);
    setText(
      "mem-breakdown",
      formatBytes(mem.used_bytes) + " / " + formatBytes(mem.total_bytes) +
      " (available: " + formatBytes(mem.available_bytes) + ")"
    );

    const swapTotal =
      typeof mem.swap_total_bytes === "number" && Number.isFinite(mem.swap_total_bytes) && mem.swap_total_bytes > 0
        ? mem.swap_total_bytes
        : 0;
    const swapUsed =
      typeof mem.swap_used_bytes === "number" && Number.isFinite(mem.swap_used_bytes) && mem.swap_used_bytes >= 0
        ? mem.swap_used_bytes
        : 0;
    const swapPct =
      swapTotal > 0 && typeof mem.swap_used_percent === "number" && Number.isFinite(mem.swap_used_percent)
        ? clampNumber(mem.swap_used_percent, 0, 100)
        : 0;
    setText("swap-summary", swapPct.toFixed(1) + "%");
    setText("hero-swap-chip", swapTotal > 0 ? "Swap " + swapPct.toFixed(0) + "%" : "Swap off");
    setText("hero-swap-val", swapPct.toFixed(1) + "%");
    setText("hero-swap-status", swapTotal > 0 ? formatBytes(swapTotal) : "disabled");
    setText(
      "hero-swap-meta",
      swapTotal > 0 ? formatBytes(swapUsed) + " / " + formatBytes(swapTotal) : "No swap configured"
    );
    setBar("swap-bar", swapPct);
    setText(
      "swap-breakdown",
      swapTotal > 0
        ? formatBytes(swapUsed) + " / " + formatBytes(swapTotal)
        : "0 B / 0 B (no swap configured)"
    );

    renderMonitoring(data.monitoring);
    renderAlerting(data.alerting);

    setText("last-updated", "Last poll: " + (data.timestamp || new Date().toISOString()));
  }

  async function start() {
    initTheme();
    initMobileTabs();
    initHistoryControls();
    initAuthBanner();
    updateClock();
    setInterval(updateClock, 1000);

    let refreshMs = 2000;
    try {
      const cfgResp = await fetch("./config.json", {
        credentials: "same-origin",
        cache: "no-store",
      });
      if (isAuthStatus(cfgResp.status)) {
        showAuthBanner(cfgResp.status);
        return;
      }
      if (!cfgResp.ok) {
        throw new Error("HTTP " + cfgResp.status + " loading ./config.json");
      }
      const cfg = await cfgResp.json();
      restBaseUrl =
        typeof cfg.restBaseUrl === "string"
          ? cfg.restBaseUrl.replace(/\/+$/, "")
          : "";
      refreshMs = Math.max(500, Number(cfg.refreshIntervalMs) || 2000);
    } catch (err) {
      const banner = byId("error-banner");
      if (banner) {
        banner.textContent = "Failed to load UI runtime config: " + err.message;
        if (banner.classList) {
          banner.classList.remove("hidden");
        }
      }
      const pill = byId("connection-status");
      if (pill) {
        pill.className = "pill pill-error";
        pill.textContent = "Config Error";
      }
      return;
    }

    async function poll() {
      const banner = byId("error-banner");
      const pill = byId("connection-status");
      const statusUrl = apiPath("/api/v1/status");
      try {
        const resp = await fetch(statusUrl, {
          credentials: "same-origin",
          cache: "no-store",
        });
        if (isAuthStatus(resp.status)) {
          showAuthBanner(resp.status);
          return;
        }
        if (!resp.ok) {
          throw new Error("HTTP " + resp.status);
        }
        const payload = await resp.json();
        renderStatus(payload);
        hideAuthBanner();
        if (banner && banner.classList) {
          banner.classList.add("hidden");
        }
        if (pill) {
          pill.className = "pill pill-ok";
          pill.textContent = "Connected";
        }
        if (!isHistoryZoomed() && (historyState.lastFetchMs === 0 || Date.now() - historyState.lastFetchMs >= HISTORY_REFRESH_MS)) {
          await fetchHistory();
        }
      } catch (err) {
        if (banner) {
          banner.textContent = "REST API unreachable (" + statusUrl + "): " + err.message;
          if (banner.classList) {
            banner.classList.remove("hidden");
          }
        }
        if (pill) {
          pill.className = "pill pill-error";
          pill.textContent = "Disconnected";
        }
      }
    }

    await poll();
    await initWebPush();
    setInterval(poll, refreshMs);
  }

  document.addEventListener("DOMContentLoaded", start);
})();
