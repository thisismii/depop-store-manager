/**
 * Create-page assist (isolated world). Loads pending Relist pack from local
 * helper and offers fill/copy. Never auto-clicks Post / submit.
 */
(function () {
  if (window.__depop_mgr_create_assist) return;
  window.__depop_mgr_create_assist = true;

  const LOCAL = "http://127.0.0.1:8787";
  const ASSIST_URL = LOCAL + "/api/refresh/assist";
  const PANEL_ID = "depop-mgr-assist-panel";

  function isCreatePage() {
    return /\/products\/create\/?/i.test(location.pathname);
  }

  function el(tag, attrs, text) {
    const node = document.createElement(tag);
    if (attrs) {
      Object.keys(attrs).forEach(function (k) {
        if (k === "className") node.className = attrs[k];
        else if (k === "type") node.type = attrs[k];
        else node.setAttribute(k, attrs[k]);
      });
    }
    if (text != null) node.textContent = text;
    return node;
  }

  async function fetchAssist() {
    const res = await fetch(ASSIST_URL, { method: "GET" });
    if (!res.ok) throw new Error("assist HTTP " + res.status);
    return res.json();
  }

  function findDescriptionField() {
    const nodes = document.querySelectorAll("textarea, [contenteditable='true']");
    for (let i = 0; i < nodes.length; i++) {
      const n = nodes[i];
      const name = ((n.getAttribute("name") || "") + " " + (n.getAttribute("aria-label") || "") + " " + (n.id || "")).toLowerCase();
      if (/desc|caption|detail|about|item/.test(name) || n.tagName === "TEXTAREA") {
        return n;
      }
    }
    return nodes[0] || null;
  }

  function findPriceField() {
    const inputs = document.querySelectorAll('input[type="text"], input[type="number"], input:not([type])');
    for (let i = 0; i < inputs.length; i++) {
      const n = inputs[i];
      const name = ((n.getAttribute("name") || "") + " " + (n.getAttribute("aria-label") || "") + " " + (n.id || "") + " " + (n.placeholder || "")).toLowerCase();
      if (/price|amount|cost|\$/.test(name)) return n;
    }
    return null;
  }

  function setFieldValue(node, value) {
    if (!node) return false;
    if (node.isContentEditable) {
      node.focus();
      node.textContent = value;
      node.dispatchEvent(new Event("input", { bubbles: true }));
      return true;
    }
    const proto = node.tagName === "TEXTAREA" ? window.HTMLTextAreaElement.prototype : window.HTMLInputElement.prototype;
    const setter = Object.getOwnPropertyDescriptor(proto, "value");
    if (setter && setter.set) setter.set.call(node, value);
    else node.value = value;
    node.dispatchEvent(new Event("input", { bubbles: true }));
    node.dispatchEvent(new Event("change", { bubbles: true }));
    return true;
  }

  async function copyText(text) {
    try {
      await navigator.clipboard.writeText(text);
      return true;
    } catch {
      return false;
    }
  }

  function removePanel() {
    const old = document.getElementById(PANEL_ID);
    if (old) old.remove();
  }

  function renderPanel(session) {
    removePanel();
    const payload = session.payload || {};
    const panel = el("div", { id: PANEL_ID, role: "dialog", "aria-label": "Depop Manager Relist assist" });
    panel.style.cssText =
      "position:fixed;z-index:2147483646;right:12px;bottom:12px;width:min(360px,calc(100vw - 24px));" +
      "background:#111;color:#f4f4f4;border:1px solid #444;border-radius:4px;padding:12px 14px;" +
      "font:13px/1.4 system-ui,sans-serif;box-shadow:0 8px 28px rgba(0,0,0,.35)";

    panel.appendChild(el("div", { style: "font-weight:700;margin:0 0 6px" }, "Relist assist"));
    panel.appendChild(
      el(
        "div",
        { style: "color:#bbb;margin:0 0 10px;font-size:12px" },
        "Confirm-gated pack. Fill/copy helpers only — you still click Post. No silent submit."
      )
    );
    panel.appendChild(
      el(
        "div",
        { style: "margin:0 0 8px;font-size:12px;color:#ddd" },
        "Price " +
          (payload.price_amount || "—") +
          " " +
          (payload.currency_name || "") +
          " · " +
          (payload.photo_count || 0) +
          " photos"
      )
    );

    const actions = el("div", { style: "display:flex;flex-wrap:wrap;gap:6px;margin:0 0 8px" });

    const fillBtn = el("button", { type: "button" }, "Fill desc + price");
    fillBtn.style.cssText = "cursor:pointer;padding:6px 10px;border:0;border-radius:3px;background:#e85d4c;color:#fff;font-weight:600";
    fillBtn.addEventListener("click", function () {
      const okDesc = setFieldValue(findDescriptionField(), payload.description || "");
      const okPrice = setFieldValue(findPriceField(), payload.price_amount || "");
      status.textContent =
        (okDesc ? "Description filled. " : "No description field found. ") +
        (okPrice ? "Price filled. " : "No price field found. ") +
        "Upload photos manually. Click Post yourself.";
    });
    actions.appendChild(fillBtn);

    const copyDesc = el("button", { type: "button" }, "Copy description");
    copyDesc.style.cssText = "cursor:pointer;padding:6px 10px;border:1px solid #666;border-radius:3px;background:#222;color:#eee";
    copyDesc.addEventListener("click", async function () {
      const ok = await copyText(payload.description || "");
      status.textContent = ok ? "Description copied." : "Copy failed.";
    });
    actions.appendChild(copyDesc);

    const copyPhotos = el("button", { type: "button" }, "Copy photo URLs");
    copyPhotos.style.cssText = copyDesc.style.cssText;
    copyPhotos.addEventListener("click", async function () {
      const urls = Array.isArray(payload.photo_urls) ? payload.photo_urls.join("\n") : "";
      const ok = await copyText(urls);
      status.textContent = ok ? "Photo URLs copied." : "Copy failed.";
    });
    actions.appendChild(copyPhotos);

    const dismiss = el("button", { type: "button" }, "Dismiss");
    dismiss.style.cssText = copyDesc.style.cssText;
    dismiss.addEventListener("click", function () {
      removePanel();
    });
    actions.appendChild(dismiss);

    panel.appendChild(actions);
    const status = el("div", { style: "font-size:12px;color:#9fd" }, "Ready. Never auto-posts.");
    panel.appendChild(status);

    if (payload.confirm_required !== false) {
      panel.appendChild(
        el(
          "div",
          { style: "margin-top:8px;font-size:11px;color:#f0c674" },
          "confirm_required: you must click Post on Depop."
        )
      );
    }

    document.documentElement.appendChild(panel);
  }

  async function boot() {
    if (!isCreatePage()) return;
    try {
      const data = await fetchAssist();
      if (!data || !data.pending || !data.session) return;
      renderPanel(data.session);
    } catch (err) {
      // Server offline — silent; seller can still create manually.
      console.warn("depop-mgr create assist", err);
    }
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", boot);
  } else {
    boot();
  }
})();
