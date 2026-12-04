const queueEl = document.getElementById("queue");
const metaEl = document.getElementById("meta");
const statusEl = document.getElementById("status");
const tabButtons = document.querySelectorAll(".tab");

const initialFilter = new URLSearchParams(location.search).get("filter");
let activeFilter =
  initialFilter === "packed" ||
  initialFilter === "skipped" ||
  initialFilter === "all" ||
  initialFilter === "pending"
    ? initialFilter
    : "pending";

function showStatus(message, kind) {
  statusEl.hidden = !message;
  statusEl.textContent = message || "";
  statusEl.dataset.kind = kind || "";
}

function formatWhen(iso) {
  if (!iso) return "—";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleString(undefined, {
    dateStyle: "medium",
    timeStyle: "short",
  });
}

function syncTabs() {
  tabButtons.forEach((btn) => {
    const on = btn.dataset.filter === activeFilter;
    btn.setAttribute("aria-selected", on ? "true" : "false");
  });
}

function setFilter(filter) {
  activeFilter = filter;
  const url = new URL(location.href);
  if (filter === "pending") {
    url.searchParams.delete("filter");
  } else {
    url.searchParams.set("filter", filter);
  }
  history.replaceState(null, "", url);
  syncTabs();
  loadQueue();
}

async function setStatus(labelId, status) {
  showStatus(`Saving ${status}…`, "");
  try {
    const res = await fetch("/api/ship/status", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ label_id: labelId, status }),
    });
    const text = await res.text();
    if (!res.ok) {
      throw new Error(text || res.statusText);
    }
    showStatus(`Marked ${status} (local only)`, "ok");
    await loadQueue();
  } catch (err) {
    showStatus(`Save failed: ${err.message}`, "error");
  }
}

function renderRow(label, index) {
  const li = document.createElement("li");
  li.className = "row";
  li.style.animationDelay = `${0.05 + index * 0.045}s`;

  const body = document.createElement("div");
  body.className = "row-body";

  const top = document.createElement("div");
  top.className = "row-top";

  const badge = document.createElement("span");
  badge.className = "badge";
  badge.dataset.status = label.status || "pending";
  badge.textContent = label.status || "pending";
  top.append(badge);

  const carrier = document.createElement("span");
  carrier.className = "badge";
  carrier.textContent = [label.carrier, label.service].filter(Boolean).join(" · ") || "carrier?";
  top.append(carrier);

  const title = document.createElement("p");
  title.className = "desc";
  title.textContent = label.title || "(untitled)";

  const meta1 = document.createElement("p");
  meta1.className = "ship-meta-line";
  meta1.textContent = [
    label.order_ref ? `Order ${label.order_ref}` : null,
    label.buyer_handle ? `@${label.buyer_handle}` : null,
    label.ship_by ? `Ship by ${label.ship_by}` : null,
  ]
    .filter(Boolean)
    .join(" · ");

  const meta2 = document.createElement("p");
  meta2.className = "ship-meta-line";
  meta2.textContent = `Received ${formatWhen(label.received_at)} · ${label.source || "fixture"}`;

  const preview = document.createElement("p");
  preview.className = "label-preview";
  preview.textContent = label.label_preview || "No preview stub.";

  const actions = document.createElement("div");
  actions.className = "row-actions";

  const packBtn = document.createElement("button");
  packBtn.type = "button";
  packBtn.className = "primary";
  packBtn.textContent = "Mark packed";
  packBtn.disabled = label.status === "packed";
  packBtn.addEventListener("click", () => setStatus(label.label_id, "packed"));

  const skipBtn = document.createElement("button");
  skipBtn.type = "button";
  skipBtn.textContent = "Skip";
  skipBtn.disabled = label.status === "skipped";
  skipBtn.addEventListener("click", () => setStatus(label.label_id, "skipped"));

  const reopenBtn = document.createElement("button");
  reopenBtn.type = "button";
  reopenBtn.textContent = "Reopen";
  reopenBtn.disabled = label.status === "pending";
  reopenBtn.hidden = label.status === "pending";
  reopenBtn.addEventListener("click", () => setStatus(label.label_id, "pending"));

  actions.append(packBtn, skipBtn, reopenBtn);

  body.append(top, title, meta1, meta2, preview, actions);
  li.append(body);
  return li;
}

async function loadQueue() {
  syncTabs();
  queueEl.replaceChildren();
  metaEl.textContent = "Loading…";
  try {
    const res = await fetch(`/api/ship?filter=${encodeURIComponent(activeFilter)}`);
    if (!res.ok) {
      throw new Error(await res.text());
    }
    const data = await res.json();
    metaEl.textContent = `${data.pending || 0} pending · ${data.packed || 0} packed · ${data.skipped || 0} skipped · fixture source`;

    const labels = data.labels || [];
    if (!labels.length) {
      const empty = document.createElement("li");
      empty.className = "row empty";
      empty.textContent =
        activeFilter === "pending"
          ? "No pending fixture labels."
          : `No ${activeFilter} labels.`;
      queueEl.append(empty);
      return;
    }
    labels.forEach((label, i) => queueEl.append(renderRow(label, i)));
  } catch (err) {
    metaEl.textContent = "Could not load ship queue";
    showStatus(err.message, "error");
  }
}

tabButtons.forEach((btn) => {
  btn.addEventListener("click", () => setFilter(btn.dataset.filter));
});

loadQueue();
