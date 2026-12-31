package settingsui

import "fmt"

// SettingsCSS returns minimal semantic-token styling scoped to GoBizKit settings panels.
// Pairs with GoUILib/v4's modular @layer tokens, base, components, utilities cascade
// and uses semantic var(--ui-*) tokens only so all 58 WCAG themes work automatically.
const SettingsCSS = `
.gbk-page-head {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 1rem;
  margin-block-end: 1.25rem;
}
.gbk-page-title-wrap {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  min-width: 0;
}
.gbk-icon-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 2.5rem;
  height: 2.5rem;
  border-radius: var(--ui-radius-md, 0.5rem);
  background: color-mix(in srgb, var(--ui-primary) 12%, transparent);
  color: var(--ui-primary);
  flex-shrink: 0;
}
.gbk-form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 1rem;
}
.gbk-col-span-2 {
  grid-column: span 2;
}
@media (max-width: 767px) {
  .gbk-form-grid {
    grid-template-columns: 1fr;
  }
  .gbk-col-span-2 {
    grid-column: span 1;
  }
}
.gbk-qr-stage {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 1rem;
  padding: 1.25rem;
  border-radius: var(--ui-radius-md, 0.5rem);
  border: 1px dashed var(--ui-border);
  background: var(--ui-bg-subtle);
  text-align: center;
}
.gbk-qr-img {
  width: 240px;
  height: 240px;
  max-width: 100%;
  object-fit: contain;
  border-radius: var(--ui-radius-sm, 0.375rem);
  background: var(--ui-surface);
  padding: 0.5rem;
  border: 1px solid var(--ui-border);
  transition: clip-path 240ms cubic-bezier(0.22, 1, 0.36, 1), opacity 180ms ease;
}
.gbk-qr-img.is-revealing {
  animation: gbk-qr-iris 260ms cubic-bezier(0.22, 1, 0.36, 1) both;
}
@keyframes gbk-qr-iris {
  from { clip-path: circle(0% at 50% 50%); opacity: 0.4; }
  to   { clip-path: circle(75% at 50% 50%); opacity: 1; }
}
.gbk-preset-row {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
}
.gbk-action-result {
  margin-block-start: 0.75rem;
}
.gbk-mono-box {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.65rem 0.9rem;
  border-radius: var(--ui-radius-md, 0.5rem);
  border: 1px solid var(--ui-border);
  background: var(--ui-bg-subtle);
  font-family: var(--ui-font-mono, ui-monospace, monospace);
  font-size: 0.875rem;
  word-break: break-all;
}
.gbk-main-pad {
  padding-block: 1.25rem 4.5rem;
}
.gbk-brand-link {
  display: inline-flex;
  align-items: center;
  gap: 0.55rem;
  text-decoration: none;
  color: inherit;
  font-weight: 700;
}
.gbk-adv-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-block-start: 0.25rem;
}
.ui-table .ui-code {
  white-space: nowrap;
}
@media (prefers-reduced-motion: reduce) {
  .gbk-qr-img.is-revealing {
    animation: none;
  }
}
`

// ClientScript returns lightweight, zero-dependency JS powering live SMTP tests,
// SMTP presets, WhatsApp QR code modal + auto-polling, device add/delete, number checks,
// and License activate/validate/deactivate actions — wired directly into GoUILib/v4's
// window.goui.confirm(), window.goui.toast(), and window.goui.announce() helpers.
func ClientScript(basePath string) string {
	return fmt.Sprintf(`
(function () {
  var BASE = %q.replace(/\/+$/, "");
  var qrPollTimer = null;

  function toast(msg, tone) {
    if (window.goui && typeof window.goui.toast === "function") {
      window.goui.toast(msg, tone || "info");
    }
    if (window.goui && typeof window.goui.announce === "function") {
      window.goui.announce(msg);
    }
  }

  function confirmPulse(btn, msg) {
    if (window.goui && typeof window.goui.confirm === "function") {
      window.goui.confirm(btn, msg);
    } else {
      toast(msg, "success");
    }
  }

  function setStatusBox(id, ok, title, detail) {
    var el = document.getElementById(id);
    if (!el) return;
    el.hidden = false;
    var tone = ok ? "ui-tone-success" : "ui-tone-danger";
    el.innerHTML =
      '<div class="ui-alert ' + tone + '" role="alert">' +
      '<div class="ui-alert-body">' +
      '<div class="ui-alert-title"></div>' +
      (detail ? '<div class="ui-alert-msg"></div>' : '') +
      '</div></div>';
    el.querySelector(".ui-alert-title").textContent = title || (ok ? "Success" : "Error");
    if (detail) {
      el.querySelector(".ui-alert-msg").textContent = detail;
    }
  }

  function readCSRF() {
    var inp = document.querySelector('input[name="csrf_token"]');
    if (inp && inp.value) return inp.value;
    var meta = document.querySelector('meta[name="csrf-token"]');
    return meta ? (meta.getAttribute("content") || "") : "";
  }

  async function postJSON(path, body) {
    var csrf = readCSRF();
    var res = await fetch(BASE + path, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "X-GoBizKit-CSRF": csrf,
        "X-CSRF-Token": csrf
      },
      body: JSON.stringify(body || {})
    });
    var data = {};
    try { data = await res.json(); } catch (_) {}
    if (!res.ok || data.ok === false) {
      throw new Error(data.error || data.message || ("HTTP " + res.status));
    }
    return data;
  }

  function stopQRPoll() {
    if (qrPollTimer) {
      clearInterval(qrPollTimer);
      qrPollTimer = null;
    }
  }

  async function openQRModal(deviceId) {
    stopQRPoll();
    var modal = document.getElementById("gbk-qr-modal");
    var img = document.getElementById("gbk-qr-img");
    var skel = document.getElementById("gbk-qr-skeleton");
    var statusEl = document.getElementById("gbk-qr-status");
    var nameEl = document.getElementById("gbk-qr-device-name");
    if (!modal) return;
    modal.hidden = false;
    if (nameEl) nameEl.textContent = deviceId;
    if (statusEl) statusEl.textContent = "Loading QR code...";
    if (img) {
      img.hidden = true;
      img.classList.remove("is-revealing");
    }
    if (skel) skel.hidden = false;

    async function fetchQR() {
      try {
        var r = await fetch(BASE + "/api/whatsapp/qr?id=" + encodeURIComponent(deviceId));
        var data = await r.json();
        if (!r.ok || data.ok === false) {
          throw new Error(data.error || "Unable to fetch QR");
        }
        if (data.status === "CONNECTED") {
          stopQRPoll();
          if (skel) skel.hidden = true;
          if (statusEl) statusEl.textContent = "Connected! Reloading device list...";
          toast("WhatsApp device connected!", "success");
          setTimeout(function () { window.location.reload(); }, 900);
          return;
        }
        if (data.dataUri && img) {
          img.src = data.dataUri;
          if (skel) skel.hidden = true;
          img.hidden = false;
          img.classList.add("is-revealing");
        }
        if (statusEl) statusEl.textContent = "Status: " + (data.status || "AUTHENTICATING") + " — waiting for scan...";
      } catch (e) {
        if (skel) skel.hidden = true;
        if (statusEl) statusEl.textContent = e.message;
      }
    }

    await fetchQR();
    qrPollTimer = setInterval(async function () {
      if (modal.hidden) { stopQRPoll(); return; }
      try {
        var sr = await fetch(BASE + "/api/whatsapp/device-status?id=" + encodeURIComponent(deviceId));
        var sdata = await sr.json();
        if (sdata && sdata.status === "CONNECTED") {
          stopQRPoll();
          if (statusEl) statusEl.textContent = "Connected! Reloading...";
          toast("WhatsApp device connected!", "success");
          setTimeout(function () { window.location.reload(); }, 800);
        }
      } catch (_) {}
    }, 3000);
  }

  document.addEventListener("click", async function (ev) {
    var preset = ev.target.closest("[data-gbk-smtp-preset]");
    if (preset) {
      var h = document.getElementById("email-host");
      var p = document.getElementById("email-port");
      var e = document.getElementById("email-encryption");
      if (h) h.value = preset.getAttribute("data-host") || "";
      if (p) p.value = preset.getAttribute("data-port") || "587";
      if (e) e.value = preset.getAttribute("data-enc") || "starttls";
      confirmPulse(preset, "Preset applied: " + preset.getAttribute("data-gbk-smtp-preset"));
      return;
    }

    var btn = ev.target.closest("[data-gbk-action]");
    if (!btn) return;
    var action = btn.getAttribute("data-gbk-action");
    btn.disabled = true;
    btn.setAttribute("aria-busy", "true");
    try {
      if (action === "email-test-conn") {
        var res = await postJSON("/api/email/test-connection", {});
        setStatusBox("gbk-email-result", true, "SMTP Connection Verified", res.message || "Connected and authenticated successfully.");
        confirmPulse(btn, "SMTP connection verified");
      } else if (action === "email-send-test") {
        var to = (document.getElementById("email-test-to") || {}).value || "";
        var sub = (document.getElementById("email-test-subject") || {}).value || "";
        var note = (document.getElementById("email-test-note") || {}).value || "";
        var res2 = await postJSON("/api/email/send-test", { to: to, subject: sub, note: note });
        setStatusBox("gbk-email-result", true, "Test Email Sent", res2.message || ("Delivered to " + to));
        confirmPulse(btn, "Test email sent to " + to);
      } else if (action === "wa-scan-qr") {
        await openQRModal(btn.getAttribute("data-device-id") || "");
      } else if (action === "wa-refresh-qr") {
        var cur = (document.getElementById("gbk-qr-device-name") || {}).textContent || "";
        if (cur) await openQRModal(cur);
      } else if (action === "wa-gen-device-name") {
        var inp = document.getElementById("wa-new-device-name");
        if (inp) {
          var d = new Date();
          var pad = function (n) { return n < 10 ? "0" + n : String(n); };
          var stamp = "" + d.getFullYear() + pad(d.getMonth() + 1) + pad(d.getDate()) + "_" + pad(d.getHours()) + pad(d.getMinutes()) + pad(d.getSeconds());
          var rnd = Math.floor(Math.random() * 0xffff).toString(16).padStart(4, "0");
          inp.value = "wa_" + stamp + "_" + rnd;
          inp.focus();
          confirmPulse(btn, "Device name generated");
        }
      } else if (action === "wa-add-device") {
        var dn = (document.getElementById("wa-new-device-name") || {}).value || "";
        var sid = (document.getElementById("wa-new-device-server") || {}).value || "";
        var desc = (document.getElementById("wa-new-device-desc") || {}).value || "";
        var defChk = document.getElementById("wa-new-device-default");
        var setDef = defChk ? Boolean(defChk.checked) : true;
        var added = await postJSON("/api/whatsapp/devices/add", { deviceName: dn, serverId: sid, description: desc, setAsDefault: setDef });
        var addModal = document.getElementById("gbk-wa-add-modal");
        if (addModal) addModal.hidden = true;
        confirmPulse(btn, "Device created: " + (added.deviceName || dn));
        await openQRModal(added.deviceId || added.deviceName || dn);
      } else if (action === "wa-delete-device") {
        var delId = btn.getAttribute("data-device-id") || "";
        if (!window.confirm("Disconnect and delete WhatsApp device '" + delId + "'?")) {
          return;
        }
        await postJSON("/api/whatsapp/devices/delete", { id: delId });
        toast("Device disconnected and deleted", "success");
        setTimeout(function () { window.location.reload(); }, 600);
      } else if (action === "wa-send-test") {
        var wto = (document.getElementById("wa-test-to") || {}).value || "";
        var wdev = (document.getElementById("wa-test-device") || {}).value || "";
        var wmsg = (document.getElementById("wa-test-message") || {}).value || "";
        var wmed = (document.getElementById("wa-test-media") || {}).value || "";
        var wres = await postJSON("/api/whatsapp/send-test", { to: wto, deviceName: wdev, message: wmsg, mediaUrl: wmed });
        setStatusBox("gbk-wa-result", true, "Message Queued", "Queue ID: " + (wres.queueId || "-") + " · Remaining Credits: " + (wres.remainingCredits != null ? wres.remainingCredits : "-"));
        confirmPulse(btn, "WhatsApp message queued!");
      } else if (action === "wa-check-number") {
        var cphone = (document.getElementById("wa-check-phone") || {}).value || "";
        var cdev = (document.getElementById("wa-check-device") || {}).value || "";
        var cres = await postJSON("/api/whatsapp/check-number", { phoneNumber: cphone, deviceName: cdev });
        setStatusBox("gbk-wa-result", Boolean(cres.isOnWhatsApp),
          cres.isOnWhatsApp ? ("Registered on WhatsApp: " + cres.phoneNumber) : ("Not on WhatsApp: " + cres.phoneNumber),
          cres.jid ? ("JID: " + cres.jid + (cres.businessAccount ? " · Business Account" : "")) : ""
        );
        if (cres.isOnWhatsApp) confirmPulse(btn, "Number is registered on WhatsApp");
      } else if (action === "wa-sync-settings") {
        var sdev = (document.getElementById("wa-webhook-device") || document.getElementById("wa-default-device") || {}).value || "";
        var sres = await postJSON("/api/whatsapp/settings/sync", { deviceName: sdev });
        setStatusBox("gbk-wa-result", true, "Device Settings Synced",
          "Device: " + (sres.deviceName || sdev || "default") +
          " · autoMarkRead=" + String(Boolean(sres.autoMarkRead)) +
          (sres.webhookUrl ? (" · Webhook: " + sres.webhookUrl) : " · No external webhook") +
          (sres.serverError ? (" · Warning: " + sres.serverError) : "")
        );
        confirmPulse(btn, "WhatsApp device settings synced");
      } else if (action === "wa-test-webhook") {
        var tdev = (document.getElementById("wa-webhook-device") || document.getElementById("wa-default-device") || {}).value || "";
        var tres = await postJSON("/api/whatsapp/webhook/test", { deviceName: tdev });
        setStatusBox("gbk-wa-result", Boolean(tres.success),
          tres.success ? ("Webhook Ping Delivered (HTTP " + (tres.statusCode || 200) + ")") : "Webhook Ping Failed",
          (tres.targetUrl ? ("Target: " + tres.targetUrl) : "") +
          (tres.latencyMs != null ? (" · Latency: " + tres.latencyMs + "ms") : "") +
          (tres.error ? (" · " + tres.error) : "")
        );
        if (tres.success) confirmPulse(btn, "Webhook test ping delivered");
      } else if (action === "lic-activate") {
        var ares = await postJSON("/api/license/activate", {});
        setStatusBox("gbk-lic-result", true, "Device Activated", ares.message || "License activated on this machine.");
        confirmPulse(btn, "License activated!");
        setTimeout(function () { window.location.reload(); }, 850);
      } else if (action === "lic-validate") {
        var vres = await postJSON("/api/license/validate", {});
        setStatusBox("gbk-lic-result", Boolean(vres.valid), vres.valid ? "License Valid" : "License Invalid", vres.message || "");
        if (vres.valid) {
          confirmPulse(btn, "License validated!");
        } else {
          toast("License validation failed", "danger");
        }
        setTimeout(function () { window.location.reload(); }, 850);
      } else if (action === "lic-deactivate") {
        if (!window.confirm("Deactivate this machine and release its activation slot?")) {
          return;
        }
        var dres = await postJSON("/api/license/deactivate", {});
        setStatusBox("gbk-lic-result", true, "Machine Deactivated", dres.message || "Activation slot released.");
        toast("Machine deactivated", "warning");
        setTimeout(function () { window.location.reload(); }, 850);
      }
    } catch (err) {
      var target = "gbk-email-result";
      if (action.indexOf("wa-") === 0) target = "gbk-wa-result";
      if (action.indexOf("lic-") === 0) target = "gbk-lic-result";
      setStatusBox(target, false, "Action Failed", err.message || String(err));
      toast(err.message || "Action failed", "danger");
    } finally {
      btn.disabled = false;
      btn.removeAttribute("aria-busy");
    }
  });
})();
`, basePath)
}
