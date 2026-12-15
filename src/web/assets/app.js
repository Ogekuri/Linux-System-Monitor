(function () {
  "use strict";

  const byId = (id) => document.getElementById(id);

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
    byId("clock-local").textContent = now.toLocaleString();
    byId("clock-utc").textContent = "UTC " + now.toISOString().replace("T", " ").slice(0, 19);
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
    if (eventsBody) {
      eventsBody.textContent = "";
      const events = Array.isArray(alerting.recent_events) ? alerting.recent_events : [];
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
          appendPillCell(tr, ev.delivery_status || "--", ev.delivery_status || "pending");
          const msg = ev.reason ? (ev.detail ? ev.reason + " — " + ev.detail : ev.reason) : (ev.detail || "-");
          appendCell(tr, msg);
          eventsBody.appendChild(tr);
        }
      }
    }
  }

  function setBar(id, pct) {
    const clamped = Math.max(0, Math.min(100, Number(pct) || 0));
    byId(id).style.width = clamped.toFixed(1) + "%";
  }

  function renderStatus(data) {
    const app = data.application || {};
    byId("app-version").textContent = "v" + (app.version || "--");
    byId("app-program").textContent = app.program || "--";
    byId("app-pid").textContent = app.pid != null ? String(app.pid) : "--";
    byId("app-pid-file").textContent = app.pid_file || "--";
    byId("app-uptime").textContent = formatDuration(app.uptime_seconds);
    byId("app-reloads").textContent = String(app.reload_count || 0);
    byId("app-soft-restarts").textContent = String(app.soft_restart_count || 0);
    byId("app-listen-addr").textContent = app.listen_address || app.http_address || app.rest_address || "--";
    byId("app-routes").textContent = "UI: / | REST: /api/v1/*";

    const tbody = byId("threads-body");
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

    const sys = data.system || {};
    const load = sys.load || {};
    const cpu = sys.cpu || {};
    const mem = sys.memory || {};

    byId("sys-hostname").textContent = sys.hostname || "--";
    byId("sys-cores").textContent = cpu.cores != null ? String(cpu.cores) : "--";
    byId("sys-load").textContent =
      [load.load1, load.load5, load.load15].map((v) => (typeof v === "number" ? v.toFixed(2) : "--")).join(" / ");
    byId("sys-uptime").textContent = formatDuration(sys.uptime_seconds);

    const cpuPct = typeof cpu.usage_percent === "number" ? cpu.usage_percent : 0;
    byId("cpu-summary").textContent = cpuPct.toFixed(1) + "%";
    setBar("cpu-bar", cpuPct);
    byId("cpu-breakdown").textContent =
      "user " + (cpu.user_percent || 0).toFixed(1) +
      "% | system " + (cpu.system_percent || 0).toFixed(1) +
      "% | idle " + (cpu.idle_percent || 0).toFixed(1) + "%";

    const memPct = typeof mem.used_percent === "number" ? mem.used_percent : 0;
    byId("mem-summary").textContent = memPct.toFixed(1) + "%";
    setBar("mem-bar", memPct);
    byId("mem-breakdown").textContent =
      formatBytes(mem.used_bytes) + " / " + formatBytes(mem.total_bytes) +
      " (available: " + formatBytes(mem.available_bytes) + ")";

    const swapPct = typeof mem.swap_used_percent === "number" ? mem.swap_used_percent : 0;
    byId("swap-summary").textContent = swapPct.toFixed(1) + "%";
    setBar("swap-bar", swapPct);
    byId("swap-breakdown").textContent =
      formatBytes(mem.swap_used_bytes) + " / " + formatBytes(mem.swap_total_bytes);

    renderMonitoring(data.monitoring);
    renderAlerting(data.alerting);

    byId("last-updated").textContent = "Last poll: " + (data.timestamp || new Date().toISOString());
  }

  async function start() {
    updateClock();
    setInterval(updateClock, 1000);

    let restBaseUrl = "";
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
      banner.textContent = "Failed to load UI runtime config: " + err.message;
      banner.classList.remove("hidden");
      byId("connection-status").className = "pill pill-error";
      byId("connection-status").textContent = "Config Error";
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
        banner.classList.add("hidden");
        pill.className = "pill pill-ok";
        pill.textContent = "Connected";
      } catch (err) {
        banner.textContent = "REST API unreachable (" + statusUrl + "): " + err.message;
        banner.classList.remove("hidden");
        pill.className = "pill pill-error";
        pill.textContent = "Disconnected";
      }
    }

    await poll();
    setInterval(poll, refreshMs);
  }

  document.addEventListener("DOMContentLoaded", start);
})();
