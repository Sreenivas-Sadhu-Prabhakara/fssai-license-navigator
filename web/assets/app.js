/* FSSAI licence navigator — local user interface.
   Talks only to this binary on the same origin. No third-party code, no
   outbound requests, no eval. */
(function () {
  "use strict";

  var FLAGS = ["importer", "exporter", "offstandard", "eou", "ecommerce", "port", "rail", "agency", "special"];
  var editing = null; /* the saved licence being changed, if any */
  var outdated = []; /* saved figures already named in their own box */

  /* The thresholds and fees the user may correct, in display order. Keys match
     the fields the binary sends and accepts. */
  var PARAM_FIELDS = [
    { key: "pettyFBOTurnoverCeilingINR", label: "Registration: turnover up to (rupees a year)", step: "1000" },
    { key: "stateLicenceTurnoverCeilingINR", label: "State Licence: turnover up to (rupees a year)", step: "100000" },
    { key: "centralMinStatesOfOperation", label: "States of operation that trigger a Central Licence", step: "1", integer: true },
    { key: "feeBasicRegistrationPerYearINR", label: "Registration fee (rupees a year)", step: "50", integer: true },
    { key: "feeStateLicencePerYearINR", label: "State Licence fee, every kind of business (rupees a year)", step: "100", integer: true },
    { key: "feeCentralLicencePerYearINR", label: "Central Licence fee (rupees a year)", step: "100", integer: true },
    { key: "feeCentralCateringPerYearINR", label: "Central Licence fee, food service on Central Government premises and at railway stations (rupees a year)", step: "100", integer: true },
    { key: "alertNoticeDays", label: "First alert (days before a due date)", step: "1", integer: true },
    { key: "alertWarningDays", label: "Second alert (days before a due date)", step: "1", integer: true },
    { key: "alertCriticalDays", label: "Final alert (days before a due date)", step: "1", integer: true }
  ];

  var DEFAULT_ANSWERS = {
    turnover: "800000",
    activity: "restaurant",
    states: "1"
  };

  var flags = {};
  var money = null;
  try {
    money = new Intl.NumberFormat("en-IN", {
      style: "currency", currency: "INR", maximumFractionDigits: 0
    });
  } catch (e) {
    money = null;
  }

  function el(id) { return document.getElementById(id); }

  function rupees(n) {
    if (typeof n !== "number" || !isFinite(n)) { return "₹0"; }
    if (money) { return money.format(Math.round(n)); }
    return "₹" + Math.round(n);
  }

  function clear(node) {
    while (node && node.firstChild) { node.removeChild(node.firstChild); }
  }

  function make(tag, text, cls) {
    var n = document.createElement(tag);
    if (text !== undefined && text !== null) { n.textContent = String(text); }
    if (cls) { n.className = cls; }
    return n;
  }

  function number(id) {
    var raw = el(id) ? el(id).value : "";
    var v = parseFloat(raw);
    if (!isFinite(v) || v < 0) { return 0; }
    return v;
  }

  function whole(id) {
    var v = Math.round(number(id));
    return v < 1 ? 1 : v;
  }

  /* ------------------------------------------------------------ the request */

  function answers() {
    var q = new URLSearchParams();
    q.set("turnover", el("turnover").value);
    q.set("activity", el("activity").value || "manufacturer");
    q.set("states", String(whole("states")));
    FLAGS.forEach(function (f) { q.set(f, flags[f] ? "1" : "0"); });
    return q.toString();
  }

  function readJSON(response) {
    return response.json().then(function (body) {
      if (!response.ok) {
        throw new Error(body && body.error ? body.error : "request failed");
      }
      return body;
    });
  }

  /* ----------------------------------------------------------- the decision */

  function fillNotes(host, lines) {
    clear(host);
    (lines || []).forEach(function (n) { host.appendChild(make("p", n)); });
  }

  /* No answer: nothing from the last one may stay on the page. */
  function renderNoAnswer(why) {
    el("tier-name").textContent = "—";
    el("tier-sub").textContent = "No answer yet: " + why + ".";
    ["warnings", "fee-rows", "fee-basis", "reasons", "notes", "checklist-intro", "checklist-rows"].forEach(function (id) { clear(el(id)); });
    el("warnings").hidden = true;
    el("export").disabled = el("print").disabled = true;
  }

  function renderDecision(d) {
    el("export").disabled = el("print").disabled = false;
    el("tier-name").textContent = d.tierName;
    el("tier-sub").textContent = d.deemed ? d.form + " needed"
      : d.form + " · issued by the " + d.authority;
    var warnings = (d.warnings || []).filter(function (w) { return outdated.indexOf(w) < 0; });
    fillNotes(el("warnings"), warnings);
    el("warnings").hidden = !warnings.length;

    var rows = el("fee-rows");
    clear(rows);
    (d.feeByYears || []).forEach(function (opt) {
      var tr = document.createElement("tr");
      tr.appendChild(make("td", opt.years === 1 ? "1 year" : opt.years + " years"));
      tr.appendChild(make("td", rupees(opt.totalINR), "num"));
      rows.appendChild(tr);
    });
    el("fee-basis").textContent = d.feeBasis + (d.feePerYearINR > 0
      ? " You can pay for any number of years at once, at any time of the year. It is not refunded if you close." : "");

    var reasons = el("reasons");
    clear(reasons);
    (d.reasons || []).forEach(function (r) { reasons.appendChild(make("li", r)); });

    fillNotes(el("notes"), d.notes);

    el("checklist-intro").textContent = d.deemed ? "Nothing to file with FSSAI."
      : (d.checklist || []).length +
      " documents for a " + d.tierName + ", applied for in " + d.form + " on FoSCoS. " +
      "The list varies by state, food category and entity type, so treat it as a starting point.";

    var list = el("checklist-rows");
    clear(list);
    (d.checklist || []).forEach(function (item) {
      var tr = document.createElement("tr");
      var first = document.createElement("td");
      first.appendChild(make("b", item.document));
      first.appendChild(document.createElement("br"));
      first.appendChild(make("span", item.note, "assumptions"));
      tr.appendChild(first);
      tr.appendChild(make("td", item.appliesTo));
      list.appendChild(tr);
    });
  }

  var pending = null;

  function compute() {
    if (pending) { window.clearTimeout(pending); }
    pending = window.setTimeout(function () {
      pending = null;
      fetch("/api/tier?" + answers(), { headers: { Accept: "application/json" } })
        .then(readJSON)
        .then(renderDecision)
        .catch(function (err) { renderNoAnswer(err.message); });
    }, 120);
  }

  /* ------------------------------------------------------------- watch list */

  function renderWatch(state) {
    if (state.asOf) {
      el("watch-asof").textContent = "Judged as of " + state.asOf +
        ". Saved on this machine only.";
    }
    var rows = el("watch-rows");
    clear(rows);
    var items = state.watchlist || [];
    if (items.length === 0) {
      var empty = document.createElement("tr");
      var cell = make("td", "No licences saved yet. Add one above and it will be watched here.");
      cell.colSpan = 5;
      empty.appendChild(cell);
      rows.appendChild(empty);
      return;
    }
    items.forEach(function (item) {
      var l = item.licence;
      var r = item.next;
      var tr = document.createElement("tr");

      tr.className = "watch";
      var name = document.createElement("td");
      name.appendChild(make("b", l.businessName));
      name.appendChild(document.createElement("br"));
      var detail = l.tier === "basic" ? "Basic Registration"
        : l.tier === "state" ? "State Licence" : "Central Licence";
      if (l.issueDate) { detail = detail + " · issued " + l.issueDate; }
      detail = detail
        + (l.expiryDate ? " · printed valid up to " + l.expiryDate : l.issueDate >= "2026-04-01" ? " · no expiry date" : " · no printed date saved");
      if (l.licenceNumber) { detail = l.licenceNumber + " · " + detail; }
      if (l.notes) { detail = detail + " · " + l.notes; }
      name.appendChild(make("span", detail, "assumptions"));
      tr.appendChild(name);

      var next = make("td", r.date || "—");
      if (r.date) {
        next.appendChild(document.createElement("br"));
        next.appendChild(make("span", r.kindLabel, "assumptions"));
      }
      tr.appendChild(next);

      var urgent = r.level === "overdue" || r.level === "critical";
      tr.appendChild(make("td", !r.date ? "—" : r.daysRemaining,
        urgent ? "num neg" : "num"));

      var status = document.createElement("td");
      status.appendChild(make("span", r.levelName, "pill"));
      tr.appendChild(status);

      var actions = document.createElement("td");
      var change = make("button", "Change", "btn ghost");
      change.type = "button";
      change.setAttribute("aria-label", "Change " + l.businessName);
      change.addEventListener("click", function () { startChange(l); });
      actions.appendChild(change);
      var remove = make("button", "Remove", "btn ghost");
      remove.type = "button";
      remove.setAttribute("data-remove", l.id);
      actions.appendChild(remove);
      tr.appendChild(actions);

      rows.appendChild(tr);

      var note = document.createElement("tr");
      note.className = "sub";
      var noteCell = document.createElement("td");
      fillNotes(noteCell, item.messages);
      noteCell.colSpan = 5;
      note.appendChild(noteCell);
      rows.appendChild(note);
    });
  }

  /* Which form field holds which part of a saved licence. */
  var LICENCE_FIELDS = {
    "l-name": "businessName", "l-number": "licenceNumber", "l-tier": "tier", "l-issued": "issueDate",
    "l-expiry": "expiryDate", "l-fee": "feeDueDate", "l-return": "returnDueDate", "l-notes": "notes"
  };

  function fillLicenceForm(l) {
    editing = l ? l.id : null;
    Object.keys(LICENCE_FIELDS).forEach(function (id) {
      if (l || id !== "l-tier") { el(id).value = (l && l[LICENCE_FIELDS[id]]) || ""; }
    });
    el("add").textContent = l ? "Save the change" : "Save this licence";
    el("cancel-change").hidden = !l;
  }

  function startChange(l) {
    fillLicenceForm(l);
    el("add-msg").textContent = "Changing " + l.businessName + ".";
    el("l-name").focus();
  }

  function addLicence() {
    var msg = el("add-msg");
    var body = {};
    Object.keys(LICENCE_FIELDS).forEach(function (id) { body[LICENCE_FIELDS[id]] = el(id).value; });
    if (editing) { body.id = editing; }
    msg.textContent = "Saving…";
    fetch("/api/licences", {
      method: "POST",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: JSON.stringify(body)
    })
      .then(readJSON)
      .then(function (state) {
        renderWatch(state);
        fillLicenceForm(null);
        msg.textContent = "Saved to the local data file.";
      })
      .catch(function (err) { msg.textContent = "Not saved: " + err.message; });
  }

  function removeLicence(id) {
    fetch("/api/licences/" + encodeURIComponent(id), {
      method: "DELETE",
      headers: { Accept: "application/json" }
    })
      .then(readJSON)
      .then(function (state) {
        if (editing === id) {
          fillLicenceForm(null);
          el("add-msg").textContent = "";
        }
        renderWatch(state);
      })
      .catch(function (err) { el("add-msg").textContent = "Not removed: " + err.message; });
  }

  /* -------------------------------------------------- thresholds and fees */

  function renderOutdated(lines) {
    outdated = lines || [];
    fillNotes(el("outdated-list"), lines);
    el("outdated").hidden = !(lines || []).length;
  }

  function takeCurrent() {
    fetch("/api/params/current", { method: "POST", headers: { Accept: "application/json" } })
      .then(readJSON)
      .then(function (body) {
        renderParams(body.params);
        renderOutdated(body.outdated);
        compute();
      })
      .catch(function (err) { fillNotes(el("outdated-list"), ["Not changed: " + err.message]); });
  }

  function renderParams(params) {
    var host = el("params-fields");
    clear(host);
    PARAM_FIELDS.forEach(function (field) {
      var wrap = make("div", null, "field");
      var label = make("label", field.label);
      label.setAttribute("for", "p-" + field.key);
      var input = document.createElement("input");
      input.type = "number";
      input.id = "p-" + field.key;
      input.min = "0";
      input.step = field.step;
      input.value = String(params[field.key]);
      wrap.appendChild(label);
      wrap.appendChild(input);
      host.appendChild(wrap);
    });
  }

  function collectParams() {
    var out = {};
    PARAM_FIELDS.forEach(function (field) {
      var input = el("p-" + field.key);
      var v = parseFloat(input ? input.value : "");
      if (!isFinite(v)) { v = 0; }
      out[field.key] = field.integer ? Math.round(v) : v;
    });
    return out;
  }

  function saveParams() {
    var msg = el("params-msg");
    msg.textContent = "Saving…";
    fetch("/api/params", {
      method: "PUT",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: JSON.stringify(collectParams())
    })
      .then(readJSON)
      .then(function (body) {
        renderParams(body.params);
        renderOutdated(body.outdated);
        msg.textContent = "Your figures are in use. The decision above has been recalculated.";
        compute();
        refreshWatch();
      })
      .catch(function (err) { msg.textContent = "Not saved: " + err.message; });
  }

  function resetParams() {
    var msg = el("params-msg");
    fetch("/api/params", { method: "DELETE", headers: { Accept: "application/json" } })
      .then(readJSON)
      .then(function (body) {
        renderParams(body.params);
        renderOutdated(body.outdated);
        msg.textContent = "Back to the published figures.";
        compute();
        refreshWatch();
      })
      .catch(function (err) { msg.textContent = "Not restored: " + err.message; });
  }

  function refreshWatch() {
    fetch("/api/licences", { headers: { Accept: "application/json" } })
      .then(readJSON)
      .then(renderWatch)
      .catch(function () { /* the next action will report it */ });
  }

  /* ------------------------------------------------------------------ setup */

  function fillSelect(select, options, chosen) {
    clear(select);
    options.forEach(function (opt) {
      var node = make("option", opt.label);
      node.value = opt.key;
      select.appendChild(node);
    });
    if (chosen) { select.value = chosen; }
  }

  function resetAnswers() {
    Object.keys(DEFAULT_ANSWERS).forEach(function (id) {
      var node = el(id);
      if (node) { node.value = DEFAULT_ANSWERS[id]; }
    });
    FLAGS.forEach(function (f) { flags[f] = false; });
    document.querySelectorAll("[data-flag]").forEach(function (button) {
      button.setAttribute("aria-pressed", "false");
    });
    compute();
  }

  function wire() {
    ["turnover", "states"].forEach(function (id) {
      var node = el(id);
      if (node) { node.addEventListener("input", compute); }
    });
    el("activity").addEventListener("change", compute);
    document.querySelectorAll("[data-flag]").forEach(function (button) {
      button.addEventListener("click", function () {
        var key = button.getAttribute("data-flag");
        flags[key] = !flags[key];
        button.setAttribute("aria-pressed", flags[key] ? "true" : "false");
        compute();
      });
    });

    el("reset").addEventListener("click", resetAnswers);
    el("print").addEventListener("click", function () { window.print(); });
    el("export").addEventListener("click", function () {
      window.location.assign("/api/checklist.csv?" + answers());
    });
    el("add").addEventListener("click", addLicence);
    el("cancel-change").addEventListener("click", function () {
      fillLicenceForm(null);
      el("add-msg").textContent = "";
    });
    el("take-current").addEventListener("click", takeCurrent);
    el("save-params").addEventListener("click", saveParams);
    el("reset-params").addEventListener("click", resetParams);

    el("watch-rows").addEventListener("click", function (event) {
      var id = event.target && event.target.getAttribute
        ? event.target.getAttribute("data-remove") : null;
      if (id) { removeLicence(id); }
    });
  }

  function start() {
    FLAGS.forEach(function (f) { flags[f] = false; });

    fetch("/api/state", { headers: { Accept: "application/json" } })
      .then(readJSON)
      .then(function (state) {
        fillSelect(el("activity"), state.activities, DEFAULT_ANSWERS.activity);
        fillSelect(el("l-tier"), state.tiers, "state");
        renderParams(state.params);
        renderOutdated(state.outdated);
        renderWatch(state);
        if (state.dataFile) {
          el("watch-asof").textContent = "Judged as of " + state.asOf +
            ". Saved on this machine only, in " + state.dataFile;
        }
        wire();
        compute();
      })
      .catch(function (err) {
        el("tier-sub").textContent = "Could not reach the local server: " + err.message;
      });
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", start);
  } else {
    start();
  }
})();
