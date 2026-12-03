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
        <td><input type="checkbox" class="row-select" aria-label="Select for Refresh" /></td>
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
      <button type="button" class="primary" id="refresh-selected" disabled>Refresh selected (<span id="selected-count">0</span>)</button>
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
    showStatus(`Starting Refresh for ${selected.length} listing(s)…`, "ok");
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
      <span>Refreshing <strong>${at + 1}</strong> of <strong>${n}</strong> selected</span>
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

function renderPack(item) {
  metaEl.textContent = `${item.age_days} days old · ${money(item.price_amount, item.currency_name)}`;
  const photos = item.photo_urls || [];
  const coverOnly = !!item.photos_cover_only;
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
      ? `<p class="keep photo-count">${photos.length} photo URLs in pack</p>`
      : "";

  const chosen = presetPrice || item.pending_price || item.price_amount;
  const pendingBit = item.pending_refresh_slug
    ? `<p class="reason">Waiting for Sync to see <code>${escapeHtml(item.pending_refresh_slug)}</code>. Then delete the old listing.</p>`
    : "";

  let bulk = readBulk();
  if (bulk && !bulk.ids.includes(item.item_id)) {
    // Deep-link outside current bulk session — leave session intact for return.
    bulk = null;
  }

  viewEl.innerHTML = `
    <p class="eyebrow"><a href="/refresh.html">← All stale</a></p>
    ${renderBulkNav(bulk, item)}
    <div class="pack">
      <section>
        <h2>Photos</h2>
        ${coverWarn}
        <div class="photos">${photoHtml}</div>
        <div class="pack-actions" style="margin-top:0.6rem">
          <button type="button" id="copy-photos" ${photos.length ? "" : "disabled"}>Copy photo URLs</button>
        </div>
      </section>
      <section>
        <h2>Description to post</h2>
        <pre class="copy-block" id="post-desc">${escapeHtml(item.post_description || "")}</pre>
        <div class="pack-actions">
          <button type="button" id="copy-desc">Copy description</button>
        </div>
      </section>
      <section class="price-card">
        <h2>Price for the new listing</h2>
        <p class="reason">${escapeHtml(item.suggested_reason || "")}</p>
        <div class="price-row">
          <span><strong>Old</strong>${escapeHtml(money(item.price_amount, item.currency_name))}</span>
          <span><strong>Signal</strong>${
            item.suggested_percent
              ? escapeHtml(`${item.suggested_amount} (−${item.suggested_percent}%)`)
              : "keep"
          }</span>
        </div>
        <label>
          You will post
          <input id="chosen-price" type="text" inputmode="decimal" value="${escapeAttr(chosen)}" />
        </label>
        <div class="pack-actions" style="margin-top:0.65rem">
          <button type="button" id="use-keep">Keep old</button>
          <button type="button" id="use-signal" ${item.suggested_percent ? "" : "disabled"}>Use signal</button>
          <button type="button" id="copy-price">Copy price</button>
        </div>
      </section>
      <section>
        <h2>Repost steps</h2>
        <ol class="steps">
          <li>
            Copy description and price. Open photos and save them if needed.
            <div class="step-actions">
              <a class="primary" href="${escapeAttr(item.create_url)}" target="_blank" rel="noopener">Open Depop create</a>
            </div>
          </li>
          <li>
            After the new listing is live, paste its URL. This does not post or delete anything.
            <input id="new-url" type="url" placeholder="https://www.depop.com/products/…" value="${
              item.pending_refresh_slug
                ? escapeAttr("https://www.depop.com/products/" + item.pending_refresh_slug + "/")
                : ""
            }" />
            <div class="step-actions">
              <button type="button" class="primary" id="save-plan">Save plan</button>
            </div>
            ${pendingBit}
          </li>
          <li>
            Delete the old listing on Depop after the new one is up.
            <div class="step-actions">
              <a href="${escapeAttr(item.old_listing_url)}" target="_blank" rel="noopener">Open old listing</a>
            </div>
          </li>
          <li>Sync. Helper retargets this item to the new Depop id and keeps first-listed date.</li>
        </ol>
      </section>
    </div>`;

  bindBulkNav(bulk, item);

  const chosenEl = document.getElementById("chosen-price");
  chosenEl.addEventListener("change", () => {
    const session = readBulk();
    if (!session || !session.ids.includes(item.item_id)) return;
    session.prices[item.item_id] = chosenEl.value.trim();
    writeBulk(session);
  });
  document.getElementById("copy-desc").addEventListener("click", () =>
    copyText("description", item.post_description || "")
  );
  document.getElementById("copy-price").addEventListener("click", () =>
    copyText("price", chosenEl.value.trim())
  );
  document.getElementById("use-keep").addEventListener("click", () => {
    chosenEl.value = item.price_amount;
    chosenEl.dispatchEvent(new Event("change"));
  });
  document.getElementById("use-signal").addEventListener("click", () => {
    chosenEl.value = item.suggested_amount;
    chosenEl.dispatchEvent(new Event("change"));
  });
  const copyPhotos = document.getElementById("copy-photos");
  if (copyPhotos) {
    copyPhotos.addEventListener("click", () =>
      copyText("photo URLs", photos.join("\n"))
    );
  }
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
        "Plan saved locally. Post if you have not yet, then delete the old listing, then Sync.",
        "ok"
      );
    } catch (err) {
      showStatus(err.message, "error");
    }
  });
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
    metaEl.textContent = "Could not load refresh queue";
    showStatus(err.message, "error");
  }
}

load();
