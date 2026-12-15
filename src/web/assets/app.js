/**
 * @brief Embedded responsive web dashboard, theme manager, and Web Push client.
 * @details Polls same-origin /api/v1/status, manages prefers-color-scheme light/dark themes with localStorage persistence, registers /sw.js for background Web Push notifications, and emits deduplicated foreground fallback alerts.
 * @satisfies PRJ-013 CTN-016 CTN-020 DES-114 DES-126 REQ-068 REQ-071 REQ-088 REQ-095 REQ-096 REQ-097 REQ-098
 */
(function () {
  "use strict";

  const THEME_STORAGE_KEY = "systemmonitor-theme-mode";
  const THEME_COLORS = {
    light: "#f2f6fa",
    dark: "#03142a",
  };
  const VALID_THEME_MODES = ["auto", "light", "dark"];

  const byId = (id) => document.getElementById(id);

  let currentThemeMode = "auto";
  let themeMediaQuery = null;
  let restBaseUrl = "";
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

  function resolveEffectiveTheme(mode) {
    if (mode === "light" || mode === "dark") {
      return mode;
    }
    if (themeMediaQuery && themeMediaQuery.matches) {
      return "dark";
    }
    return "light";
  }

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
  }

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

    const saved = safeReadStorage(THEME_STORAGE_KEY);
    applyTheme(VALID_THEME_MODES.includes(saved) ? saved : "auto");

    for (const candidate of VALID_THEME_MODES) {
      const btn = byId("theme-" + candidate);
      if (btn && typeof btn.addEventListener === "function") {
        btn.addEventListener("click", () => {
          safeWriteStorage(THEME_STORAGE_KEY, candidate);
          applyTheme(candidate);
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
        return "pill pill-ok";
      case "standby":
      case "skipped":
      case "suppressed":
        return "pill pill-standby";
      case "error":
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

  function updatePushControlsUI(statusText) {
    const btn = byId("push-toggle-btn");
    if (btn) {
      btn.disabled = pushState.busy || !pushState.supported || !pushState.serverEnabled;
      btn.textContent = pushState.subscribed ? "Disable Web Push" : "Enable Web Push";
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
      const cfgResp = await fetch(restBaseUrl + "/api/v1/push/config", { cache: "no-store" });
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
      const reg = await navigator.serviceWorker.register("/sw.js", { scope: "/" });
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
          await fetch(restBaseUrl + "/api/v1/push/unsubscribe", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ endpoint }),
          });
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
      const resp = await fetch(restBaseUrl + "/api/v1/push/subscribe", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(subJSON),
      });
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
      if (canNotify && (ev.type === "firing" || ev.type === "resolved" || ev.type === "repeat")) {
        try {
          new Notification("Linux System Monitor: " + String(ev.type || "alert").toUpperCase(), {
            body: (ev.key || "system") + " — " + (ev.detail || ev.sample_state || "state changed"),
            tag: "systemmonitor:" + (ev.key || "alert"),
            icon: "/icons/icon-192x192.png",
          });
        } catch {
          // Ignore environments where Notification constructor is restricted.
        }
      }
    }
  }

  function renderMonitoring(mon) {
    if (!mon || typeof mon !== "object") {
      return;
    }
    setText("monitoring-poll-interval", mon.poll_interval_sec != null ? String(mon.poll_interval_sec) + "s" : "--");
    setText("monitoring-active-modules", mon.active_modules != null ? String(mon.active_modules) : "0");
    setText("monitoring-dropped-samples", String(mon.dropped_samples || 0));

    const tbody = byId("monitoring-body");
    if (!tbody) {
      return;
    }
    tbody.textContent = "";
    const modules = Array.isArray(mon.modules) ? mon.modules : [];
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
    }
  }

  function renderAlerting(alerting) {
    if (!alerting || typeof alerting !== "object") {
      return;
    }
    setText("alerting-enabled", alerting.enabled ? "enabled" : "disabled");
    setText("alerting-pushover-status", alerting.pushover_configured ? "configured" : "not configured");
    const wpLabel = alerting.web_push_enabled
      ? "enabled (" + String(alerting.web_push_subscribers || 0) + " subscribed)"
      : "disabled";
    setText("alerting-webpush-status", wpLabel);
    setText("alerting-active-count", String(alerting.active_alerts || 0));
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

  function setBar(id, pct) {
    const el = byId(id);
    if (!el || !el.style) {
      return;
    }
    const clamped = Math.max(0, Math.min(100, Number(pct) || 0));
    el.style.width = clamped.toFixed(1) + "%";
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

    const tbody = byId("threads-body");
    if (tbody) {
      tbody.textContent = "";
      const threads = Array.isArray(data.threads) ? data.threads : [];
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

    setText("sys-hostname", sys.hostname || "--");
    setText("sys-cores", cpu.cores != null ? String(cpu.cores) : "--");
    setText(
      "sys-load",
      [load.load1, load.load5, load.load15].map((v) => (typeof v === "number" ? v.toFixed(2) : "--")).join(" / ")
    );
    setText("sys-uptime", formatDuration(sys.uptime_seconds));

    const cpuPct = typeof cpu.usage_percent === "number" ? cpu.usage_percent : 0;
    setText("cpu-summary", cpuPct.toFixed(1) + "%");
    setBar("cpu-bar", cpuPct);
    setText(
      "cpu-breakdown",
      "user " + (cpu.user_percent || 0).toFixed(1) +
      "% | system " + (cpu.system_percent || 0).toFixed(1) +
      "% | idle " + (cpu.idle_percent || 0).toFixed(1) + "%"
    );

    const memPct = typeof mem.used_percent === "number" ? mem.used_percent : 0;
    setText("mem-summary", memPct.toFixed(1) + "%");
    setBar("mem-bar", memPct);
    setText(
      "mem-breakdown",
      formatBytes(mem.used_bytes) + " / " + formatBytes(mem.total_bytes) +
      " (available: " + formatBytes(mem.available_bytes) + ")"
    );

    const swapPct = typeof mem.swap_used_percent === "number" ? mem.swap_used_percent : 0;
    setText("swap-summary", swapPct.toFixed(1) + "%");
    setBar("swap-bar", swapPct);
    setText(
      "swap-breakdown",
      formatBytes(mem.swap_used_bytes) + " / " + formatBytes(mem.swap_total_bytes)
    );

    renderMonitoring(data.monitoring);
    renderAlerting(data.alerting);

    setText("last-updated", "Last poll: " + (data.timestamp || new Date().toISOString()));
  }

  async function start() {
    initTheme();
    updateClock();
    setInterval(updateClock, 1000);

    let refreshMs = 2000;
    try {
      const cfgResp = await fetch("/config.json", { cache: "no-store" });
      if (!cfgResp.ok) {
        throw new Error("HTTP " + cfgResp.status + " loading /config.json");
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
      const statusUrl = restBaseUrl + "/api/v1/status";
      try {
        const resp = await fetch(statusUrl, { cache: "no-store" });
        if (!resp.ok) {
          throw new Error("HTTP " + resp.status);
        }
        const payload = await resp.json();
        renderStatus(payload);
        if (banner && banner.classList) {
          banner.classList.add("hidden");
        }
        if (pill) {
          pill.className = "pill pill-ok";
          pill.textContent = "Connected";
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
