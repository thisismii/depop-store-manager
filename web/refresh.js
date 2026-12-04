const metaEl = document.getElementById("meta");
const statusEl = document.getElementById("status");
const viewEl = document.getElementById("view");
const params = new URLSearchParams(location.search);
const itemID = params.get("item_id") || "";
const presetPrice = params.get("price") || "";
const itemIDsParam = params.get("item_ids") || "";

const BULK_KEY = "depop.refreshBulk";

function showStatus(message, kind) {
  statusEl.hidden = !message;
  statusEl.textContent = message || "";
  statusEl.dataset.kind = kind || "";
}

function money(amount, currency) {
  const cur = currency || "USD";
  return `${amount || "—"} ${cur}`;
}

async function copyText(label, text) {
  try {
    await navigator.clipboard.writeText(text);
    showStatus(`Copied ${label}`, "ok");
  } catch (err) {
    showStatus(`Copy failed: ${err.message}`, "error");
  }
}

function discountLocal(amount, pct) {
  const cents = Math.round(Number(String(amount).replace(",", "")) * 100);
  if (!Number.isFinite(cents)) return amount;
  const p = Number(pct);
  if (!p) return (cents / 100).toFixed(2);
  const next = Math.round((cents * (100 - p) + 50) / 100);
  return (next / 100).toFixed(2);
}

function readBulk() {
  try {
    const raw = sessionStorage.getItem(BULK_KEY);
    if (!raw) return null;
    const data = JSON.parse(raw);
    if (!data || !Array.isArray(data.ids) || !data.ids.length) return null;
    return {
      ids: data.ids.map(String),
      prices: data.prices && typeof data.prices === "object" ? data.prices : {},
      index: Number.isFinite(data.index) ? data.index : 0,
    };
  } catch {
    return null;
  }
}

function writeBulk(bulk) {
  if (!bulk || !bulk.ids || !bulk.ids.length) {
    sessionStorage.removeItem(BULK_KEY);
    return;
  }
  sessionStorage.setItem(
    BULK_KEY,
    JSON.stringify({
      ids: bulk.ids,
      prices: bulk.prices || {},
      index: bulk.index || 0,
    })
  );
}

function clearBulk() {
  sessionStorage.removeItem(BULK_KEY);
}

function startBulk(ids, prices) {
  const clean = [...new Set((ids || []).map(String).filter(Boolean))];
  if (!clean.length) return false;
  writeBulk({ ids: clean, prices: prices || {}, index: 0 });
  const first = clean[0];
  const price = (prices && prices[first]) || "";
  const url = new URL("/refresh.html", location.origin);
  url.searchParams.set("item_id", first);
  if (price) url.searchParams.set("price", price);
  location.href = url.pathname + url.search;
  return true;
}

function goBulkIndex(bulk, index) {
  if (!bulk || index < 0 || index >= bulk.ids.length) return;
  bulk.index = index;
  writeBulk(bulk);
  const id = bulk.ids[index];
  const price = bulk.prices[id] || "";
  const url = new URL("/refresh.html", location.origin);
  url.searchParams.set("item_id", id);
  if (price) url.searchParams.set("price", price);
  location.href = url.pathname + url.search;
}

function selectedQueueRows() {
  return [...viewEl.querySelectorAll(".row-select:checked")].map((cb) => {
    const tr = cb.closest("tr");
    return {
      item_id: tr.dataset.itemId,
      price: tr.querySelector(".chosen")?.value?.trim() || tr.dataset.old || "",
    };
  });
}

function updateSelectChrome() {
  const boxes = [...viewEl.querySelectorAll(".row-select")];
  const checked = boxes.filter((b) => b.checked);
  const btn = document.getElementById("refresh-selected");
  const countEl = document.getElementById("selected-count");
  const master = document.getElementById("select-all");
  if (countEl) countEl.textContent = String(checked.length);
  if (btn) btn.disabled = checked.length === 0;
  if (master && boxes.length) {
    master.checked = checked.length === boxes.length;
    master.indeterminate = checked.length > 0 && checked.length < boxes.length;
  }
}

function renderQueue(data) {
  const items = data.items || [];
  metaEl.textContent = items.length
    ? `@${data.shop_username} · ${items.length} stale (≥${data.stale_days}d)`
    : `@${data.shop_username} · no stale listings`;

  if (!items.length) {
    viewEl.innerHTML =
      `<p class="empty-refresh">No active listings ≥${data.stale_days} days old. Sync first, then come back.</p>`;
    return;
  }

  const rows = items
    .map((item) => {
      const sugClass = item.suggested_percent ? "cut" : "keep";
      const sugLabel = item.suggested_percent
        ? `${item.suggested_amount} (−${item.suggested_percent}%)`
        : "same";
      const chosen = item.pending_price || item.price_amount;
      const thumb = item.cover_url
        ? `<img class="thumb" src="${escapeAttr(item.cover_url)}" alt="" loading="lazy" referrerpolicy="no-referrer" />`
        : "";
      const waiting = item.pending_refresh_slug
        ? `<div class="keep">waiting on ${escapeHtml(item.pending_refresh_slug)}</div>`
        : "";
      const photoBit = item.photos_cover_only
        ? `<div class="warn-inline">cover only</div>`
        : item.photo_count > 1
          ? `<div class="keep">${item.photo_count} photos</div>`
          : "";
      return `<tr data-item-id="${escapeAttr(item.item_id)}" data-old="${escapeAttr(item.price_amount)}" data-suggested="${escapeAttr(item.suggested_amount)}" data-suggested-pct="${item.suggested_percent}">
        <td><input type="checkbox" class="row-select" aria-label="Select for Relist" /></td>
        <td>${thumb}</td>
        <td>${item.age_days}d${waiting}${photoBit}</td>
        <td>${escapeHtml(item.price_amount)}</td>
        <td class="${sugClass}">${escapeHtml(sugLabel)}</td>
        <td><input type="text" inputmode="decimal" class="chosen" value="${escapeAttr(chosen)}" aria-label="New listing price" /></td>
        <td><a class="open-pack" href="/refresh.html?item_id=${encodeURIComponent(item.item_id)}">Open pack</a></td>
      </tr>`;
    })
    .join("");

  viewEl.innerHTML = `
    <div class="blanket">
      <label class="select-all-label"><input type="checkbox" id="select-all" /> Select all</label>
      <button type="button" class="primary" id="refresh-selected" disabled>Relist selected (<span id="selected-count">0</span>)</button>
      <label for="blanket-pct">Blanket discount %</label>
      <input id="blanket-pct" type="number" min="0" max="90" step="1" value="" placeholder="0" />
      <button type="button" id="apply-blanket">Apply to all chosen</button>
      <button type="button" id="reset-keep">Reset to keep</button>
      <span class="keep">Default is keep old price. Signals are Depop’s 15% / 25% presets. Nothing posts by itself.</span>
    </div>
    <table class="price-table">
      <thead>
        <tr>
          <th></th>
          <th></th>
          <th>Age</th>
          <th>Old</th>
          <th>Signal</th>
          <th>New listing</th>
          <th></th>
        </tr>
      </thead>
      <tbody>${rows}</tbody>
    </table>`;

  document.getElementById("select-all").addEventListener("change", (e) => {
    viewEl.querySelectorAll(".row-select").forEach((cb) => {
      cb.checked = e.target.checked;
    });
    updateSelectChrome();
  });
  viewEl.querySelectorAll(".row-select").forEach((cb) => {
    cb.addEventListener("change", updateSelectChrome);
  });
  document.getElementById("refresh-selected").addEventListener("click", () => {
    const selected = selectedQueueRows();
    if (!selected.length) {
      showStatus("Select at least one stale listing", "error");
      return;
    }
    const prices = {};
    selected.forEach((row) => {
      prices[row.item_id] = row.price;
    });
    showStatus(`Starting Relist for ${selected.length} listing(s)…`, "ok");
    startBulk(
      selected.map((r) => r.item_id),
      prices
    );
  });

  document.getElementById("apply-blanket").addEventListener("click", () => {
    const pct = Number(document.getElementById("blanket-pct").value);
    if (!Number.isFinite(pct) || pct < 0) {
      showStatus("Enter a discount percent", "error");
      return;
    }
    document.querySelectorAll(".price-table tbody tr").forEach((tr) => {
      const input = tr.querySelector(".chosen");
      input.value = discountLocal(tr.dataset.old, pct);
    });
    showStatus(`Applied ${pct}% off to chosen prices. Open a pack to copy and post.`, "ok");
  });
  document.getElementById("reset-keep").addEventListener("click", () => {
    document.querySelectorAll(".price-table tbody tr").forEach((tr) => {
      tr.querySelector(".chosen").value = tr.dataset.old;
    });
    showStatus("Chosen prices reset to keep.", "ok");
  });
  viewEl.querySelectorAll(".open-pack").forEach((a) => {
    a.addEventListener("click", (e) => {
      const tr = a.closest("tr");
      const chosen = tr.querySelector(".chosen")?.value?.trim();
      if (!chosen) return;
      e.preventDefault();
      clearBulk();
      const url = new URL(a.href, location.origin);
      url.searchParams.set("price", chosen);
      location.href = url.pathname + url.search;
    });
  });
  updateSelectChrome();
}

function renderBulkNav(bulk, item) {
  if (!bulk) return "";
  const idx = bulk.ids.indexOf(item.item_id);
  const at = idx >= 0 ? idx : bulk.index || 0;
  const n = bulk.ids.length;
  const prevDisabled = at <= 0 ? "disabled" : "";
  const nextDisabled = at >= n - 1 ? "disabled" : "";
  return `
    <div class="bulk-nav" data-bulk-index="${at}">
      <span>Relisting <strong>${at + 1}</strong> of <strong>${n}</strong> selected</span>
      <div class="pack-actions">
        <button type="button" id="bulk-prev" ${prevDisabled}>Previous</button>
        <button type="button" id="bulk-next" ${nextDisabled}>Next</button>
        <button type="button" id="bulk-done">Done / back to queue</button>
      </div>
    </div>`;
}

function bindBulkNav(bulk, item) {
  if (!bulk) return;
  const idx = bulk.ids.indexOf(item.item_id);
  const at = idx >= 0 ? idx : bulk.index || 0;
  bulk.index = at;
  writeBulk(bulk);
  const prev = document.getElementById("bulk-prev");
  const next = document.getElementById("bulk-next");
  const done = document.getElementById("bulk-done");
  if (prev) {
    prev.addEventListener("click", () => goBulkIndex(bulk, at - 1));
  }
  if (next) {
    next.addEventListener("click", () => goBulkIndex(bulk, at + 1));
  }
  if (done) {
    done.addEventListener("click", () => {
      clearBulk();
      location.href = "/refresh.html";
    });
  }
}

function syncPriceModeChrome(mode, item, chosenEl) {
  const keepBtn = document.getElementById("price-keep");
  const cutBtn = document.getElementById("price-cut");
  const cutControls = document.getElementById("cut-controls");
  if (keepBtn) keepBtn.setAttribute("aria-pressed", mode === "keep" ? "true" : "false");
  if (cutBtn) cutBtn.setAttribute("aria-pressed", mode === "cut" ? "true" : "false");
  if (cutControls) cutControls.hidden = mode !== "cut";
  if (mode === "keep") {
    chosenEl.value = item.price_amount;
  } else if (!chosenEl.value || chosenEl.value === item.price_amount) {
    chosenEl.value = item.suggested_amount || discountLocal(item.price_amount, 15);
  }
  chosenEl.dispatchEvent(new Event("change"));
}

function phaseLabel(phase) {
  switch (phase) {
    case "planned":
      return "planned — confirm create on Depop";
    case "created":
      return "created — confirm delete old";
    case "delete_confirmed":
      return "delete confirmed — Sync to retarget";
    case "retargeted":
      return "retargeted — identity kept";
    default:
      return "not started";
  }
}

function renderPhaseSteps(phase) {
  const steps = [
    { id: "planned", label: "Confirm Relist" },
    { id: "created", label: "Created" },
    { id: "delete_confirmed", label: "Delete confirmed" },
    { id: "retargeted", label: "Retargeted" },
  ];
  const order = { "": 0, planned: 1, created: 2, delete_confirmed: 3, retargeted: 4 };
  const cur = order[phase] || 0;
  return `<ol class="phase-rail" aria-label="Relist progress">
    ${steps
      .map((s, i) => {
        const n = i + 1;
        const state = cur > n ? "done" : cur === n ? "current" : "todo";
        return `<li data-state="${state}">${escapeHtml(s.label)}</li>`;
      })
      .join("")}
  </ol>`;
}

async function postRelist(body) {
  const res = await fetch("/api/refresh/relist", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  const text = await res.text();
  if (!res.ok) throw new Error(text || `${res.status}`);
  return JSON.parse(text);
}

function renderPack(item) {
  metaEl.textContent = `${item.age_days} days old · ${money(item.price_amount, item.currency_name)}`;
  const photos = item.photo_urls || [];
  const coverOnly = !!item.photos_cover_only;
  const phase = item.relist_phase || "";
  const photoHtml = photos.length
    ? photos
        .map(
          (url, i) =>
            `<a href="${escapeAttr(url)}" target="_blank" rel="noopener"><img src="${escapeAttr(url)}" alt="Photo ${i + 1}" loading="lazy" referrerpolicy="no-referrer" /></a>`
        )
        .join("")
    : `<p class="reason">No photo URLs stored yet. Sync again with extension 0.7.0+ or copy photos from the old listing.</p>`;

  const coverWarn = coverOnly
    ? `<p class="cover-warn" role="status">Cover only — Sync stored fewer than 2 photo URLs. Confirm you have every photo before creating the new listing (or re-Sync from Selling Hub).</p>`
    : photos.length > 1
      ? `<p class="keep photo-count">${photos.length} photos in pack</p>`
      : "";

  const chosen = presetPrice || item.pending_price || item.price_amount;
  const startCut =
    String(chosen) !== "" && String(chosen) !== String(item.price_amount);
  const pendingBit = item.pending_refresh_slug
    ? `<p class="reason">Waiting for Sync to see <code>${escapeHtml(item.pending_refresh_slug)}</code>.</p>`
    : "";

  let bulk = readBulk();
  if (bulk && !bulk.ids.includes(item.item_id)) {
    // Deep-link outside current bulk session — leave session intact for return.
    bulk = null;
  }

  const cutLabel = item.suggested_percent
    ? `Cut (−${item.suggested_percent}%)`
    : "Cut";

  const confirmCreateDisabled = phase === "created" || phase === "delete_confirmed" || phase === "retargeted";
  const confirmCreatedDisabled = phase !== "planned" && phase !== "created";
  const confirmDeleteDisabled = phase !== "created" && phase !== "delete_confirmed";

  viewEl.innerHTML = `
    <p class="eyebrow"><a href="/refresh.html">← All stale</a></p>
    ${renderBulkNav(bulk, item)}
    <div class="pack">
      <section class="jump-card">
        <h2>Relist with confirms</h2>
        <p class="phase-status" role="status">Phase: <strong>${escapeHtml(phaseLabel(phase))}</strong></p>
        ${renderPhaseSteps(phase)}
        <p class="reason">Confirm before create and before delete. Extension may fill/copy the pack — you still click Post on Depop. Nothing silent-submits.</p>
        <div class="price-toggle" role="group" aria-label="Price for new listing">
          <button type="button" class="toggle-btn" id="price-keep" aria-pressed="${startCut ? "false" : "true"}">Keep ${escapeHtml(money(item.price_amount, item.currency_name))}</button>
          <button type="button" class="toggle-btn" id="price-cut" aria-pressed="${startCut ? "true" : "false"}">${escapeHtml(cutLabel)}</button>
        </div>
        <div id="cut-controls" class="cut-controls" ${startCut ? "" : "hidden"}>
          <p class="reason">${escapeHtml(item.suggested_reason || "Optional cut. No auto discount.")}</p>
          <div class="pack-actions">
            <button type="button" id="use-signal" ${item.suggested_percent ? "" : "disabled"}>Use ${
              item.suggested_percent ? `${item.suggested_percent}% signal` : "signal"
            }</button>
            <button type="button" id="use-15">15% off</button>
            <button type="button" id="use-25">25% off</button>
          </div>
        </div>
        <label class="chosen-price-label">
          You will post
          <input id="chosen-price" type="text" inputmode="decimal" value="${escapeAttr(chosen)}" />
        </label>
        <div class="jump-actions">
          <button type="button" class="jump-primary" id="confirm-relist" ${confirmCreateDisabled ? "disabled" : ""}>1. Confirm Relist + open create</button>
          <a class="ghost jump-link" id="open-depop-create" href="${escapeAttr(item.create_url)}" target="_blank" rel="noopener">Open Depop create only</a>
          <button type="button" class="ghost" id="copy-price">Copy price</button>
        </div>
      </section>
      <section>
        <h2>Exact pack</h2>
        <p class="reason">Description and photos stay exact by default. Copy only if you need them for the create form.</p>
        ${coverWarn}
        <div class="photos">${photoHtml}</div>
        <pre class="copy-block" id="post-desc">${escapeHtml(item.post_description || "")}</pre>
        <div class="pack-actions">
          <button type="button" id="copy-desc">Copy description</button>
          <button type="button" id="copy-photos" ${photos.length ? "" : "disabled"}>Copy photo URLs</button>
        </div>
      </section>
      <section>
        <h2>After you post</h2>
        <ol class="steps">
          <li>
            Paste the new listing URL, then confirm created (local only — does not post or delete).
            <input id="new-url" type="url" placeholder="https://www.depop.com/products/…" value="${
              item.pending_refresh_slug
                ? escapeAttr("https://www.depop.com/products/" + item.pending_refresh_slug + "/")
                : ""
            }" />
            <div class="step-actions">
              <button type="button" class="primary" id="confirm-created" ${confirmCreatedDisabled ? "disabled" : ""}>2. Confirm created</button>
              <button type="button" class="ghost" id="save-plan">Save URL only</button>
            </div>
            ${pendingBit}
          </li>
          <li>
            Confirm delete of the old listing on Depop after the new one is live.
            <div class="step-actions">
              <button type="button" class="primary" id="confirm-delete" ${confirmDeleteDisabled ? "disabled" : ""}>3. Confirm delete old</button>
              <a href="${escapeAttr(item.old_listing_url)}" target="_blank" rel="noopener" id="open-old-listing">Open old listing</a>
            </div>
          </li>
          <li>4. Sync. Helper retargets this item to the new Depop id and keeps <code>item_id</code> / first-listed date.</li>
        </ol>
      </section>
    </div>`;

  bindBulkNav(bulk, item);

  const chosenEl = document.getElementById("chosen-price");
  const priceLabel = document.querySelector(".chosen-price-label");

  function persistChosen() {
    const session = readBulk();
    if (!session || !session.ids.includes(item.item_id)) return;
    session.prices[item.item_id] = chosenEl.value.trim();
    writeBulk(session);
  }

  function setMode(mode) {
    syncPriceModeChrome(mode, item, chosenEl);
    if (priceLabel) priceLabel.hidden = mode === "keep";
    if (mode === "keep") {
      chosenEl.readOnly = true;
    } else {
      chosenEl.readOnly = false;
      priceLabel.hidden = false;
    }
  }

  chosenEl.addEventListener("change", persistChosen);
  document.getElementById("price-keep").addEventListener("click", () => setMode("keep"));
  document.getElementById("price-cut").addEventListener("click", () => setMode("cut"));
  setMode(startCut ? "cut" : "keep");
  bindCutPresets(item, chosenEl);

  document.getElementById("copy-desc").addEventListener("click", () =>
    copyText("description", item.post_description || "")
  );
  document.getElementById("copy-price").addEventListener("click", () =>
    copyText("price", chosenEl.value.trim())
  );
  const copyPhotos = document.getElementById("copy-photos");
  if (copyPhotos) {
    copyPhotos.addEventListener("click", () =>
      copyText("photo URLs", photos.join("\n"))
    );
  }

  document.getElementById("confirm-relist").addEventListener("click", async () => {
    showStatus("");
    const ok = window.confirm(
      "Confirm Relist?\n\nThis saves a local plan and opens Depop create with an assist pack.\nYou still click Post on Depop — nothing auto-posts."
    );
    if (!ok) {
      showStatus("Relist not confirmed.", "error");
      return;
    }
    try {
      const data = await postRelist({
        item_id: item.item_id,
        action: "plan",
        price_amount: chosenEl.value.trim(),
        open_assist: true,
      });
      showStatus(data.note || "Relist planned. Opening Depop create…", "ok");
      window.open(data.create_url || item.create_url, "_blank", "noopener");
      // Reload pack so phase chrome updates.
      setTimeout(() => load(), 400);
    } catch (err) {
      showStatus(err.message, "error");
    }
  });

  document.getElementById("confirm-created").addEventListener("click", async () => {
    showStatus("");
    const url = document.getElementById("new-url").value.trim();
    if (!url) {
      showStatus("Paste the new listing URL first", "error");
      return;
    }
    const ok = window.confirm(
      "Confirm the new listing is live?\n\nSaves the URL locally and advances to delete-confirm.\nDoes not post or delete on Depop."
    );
    if (!ok) return;
    try {
      const data = await postRelist({
        item_id: item.item_id,
        action: "created",
        price_amount: chosenEl.value.trim(),
        listing_url: url,
      });
      showStatus(data.note || "Created phase saved.", "ok");
      setTimeout(() => load(), 300);
    } catch (err) {
      showStatus(err.message, "error");
    }
  });

  document.getElementById("confirm-delete").addEventListener("click", async () => {
    showStatus("");
    const ok = window.confirm(
      "Confirm delete of the OLD listing?\n\nThis records a local confirm only.\nYou still delete on Depop yourself (open old listing). No silent delete."
    );
    if (!ok) return;
    try {
      const data = await postRelist({
        item_id: item.item_id,
        action: "delete",
      });
      showStatus(data.note || "Delete confirmed locally. Sync after old listing is gone.", "ok");
      if (item.old_listing_url) {
        window.open(item.old_listing_url, "_blank", "noopener");
      }
      setTimeout(() => load(), 300);
    } catch (err) {
      showStatus(err.message, "error");
    }
  });

  document.getElementById("save-plan").addEventListener("click", async () => {
    showStatus("");
    try {
      const res = await fetch("/api/refresh/plan", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          item_id: item.item_id,
          price_amount: chosenEl.value.trim(),
          listing_url: document.getElementById("new-url").value.trim(),
        }),
      });
      const text = await res.text();
      if (!res.ok) throw new Error(text || `${res.status}`);
      showStatus(
        "URL saved locally. Prefer Confirm created when the new listing is live, then confirm delete, then Sync.",
        "ok"
      );
      setTimeout(() => load(), 300);
    } catch (err) {
      showStatus(err.message, "error");
    }
  });
}

function bindCutPresets(item, chosenEl) {
  const signal = document.getElementById("use-signal");
  const use15 = document.getElementById("use-15");
  const use25 = document.getElementById("use-25");
  if (signal && !signal.dataset.bound) {
    signal.dataset.bound = "1";
    signal.addEventListener("click", () => {
      chosenEl.value = item.suggested_amount || discountLocal(item.price_amount, 15);
      chosenEl.dispatchEvent(new Event("change"));
    });
  }
  if (use15 && !use15.dataset.bound) {
    use15.dataset.bound = "1";
    use15.addEventListener("click", () => {
      chosenEl.value = discountLocal(item.price_amount, 15);
      chosenEl.dispatchEvent(new Event("change"));
    });
  }
  if (use25 && !use25.dataset.bound) {
    use25.dataset.bound = "1";
    use25.addEventListener("click", () => {
      chosenEl.value = discountLocal(item.price_amount, 25);
      chosenEl.dispatchEvent(new Event("change"));
    });
  }
}

function escapeHtml(s) {
  return String(s || "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

function escapeAttr(s) {
  return escapeHtml(s).replaceAll("'", "&#39;");
}

async function load() {
  showStatus("");
  try {
    if (!itemID && itemIDsParam) {
      const ids = itemIDsParam
        .split(",")
        .map((s) => s.trim())
        .filter(Boolean);
      if (ids.length) {
        startBulk(ids, {});
        return;
      }
    }
    if (itemID) {
      const res = await fetch(`/api/refresh/item?item_id=${encodeURIComponent(itemID)}`);
      const text = await res.text();
      if (!res.ok) throw new Error(text || `${res.status}`);
      const data = JSON.parse(text);
      renderPack(data.item);
      return;
    }
    const res = await fetch("/api/refresh");
    const text = await res.text();
    if (!res.ok) throw new Error(text || `${res.status}`);
    renderQueue(JSON.parse(text));
  } catch (err) {
    metaEl.textContent = "Could not load Relist queue";
    showStatus(err.message, "error");
  }
}

load();
