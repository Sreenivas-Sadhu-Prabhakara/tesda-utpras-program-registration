/* TESDA UTPRAS Program Registration Assistant — the local interface.
 *
 * Every rule lives in the Go package behind /api. This file reads the answers
 * and draws them; it works nothing out for itself, so there is no second copy
 * of the ratio arithmetic or the certificate-date checks to drift out of step
 * with the one that is tested.
 *
 * Everything is built with createElement and textContent rather than innerHTML:
 * a trainer's name, a TR line and a citation are whatever the registrar typed,
 * and they go into the page as text and never as markup. */
(function () {
  "use strict";

  /* ---------- small helpers ---------- */

  function el(tag, className, text) {
    var node = document.createElement(tag);
    if (className) node.className = className;
    if (text !== undefined && text !== null) node.textContent = String(text);
    return node;
  }

  function clear(node) { while (node.firstChild) node.removeChild(node.firstChild); }

  function byId(id) { return document.getElementById(id); }

  function flash(message, level) {
    var box = byId("flash");
    box.textContent = message;
    if (level) box.setAttribute("data-level", level); else box.removeAttribute("data-level");
    box.hidden = !message;
  }

  function fail(err) { flash(err && err.message ? err.message : String(err), "bad"); }

  function api(method, path, body) {
    var options = { method: method, headers: {} };
    if (body !== undefined) {
      options.headers["Content-Type"] = "application/json";
      options.body = JSON.stringify(body);
    }
    return fetch(path, options).then(function (response) {
      var type = response.headers.get("Content-Type") || "";
      if (type.indexOf("application/json") < 0) {
        if (!response.ok) throw new Error("the tool returned " + response.status);
        return response.text();
      }
      return response.json().then(function (payload) {
        if (!response.ok) throw new Error((payload && payload.error) || ("the tool returned " + response.status));
        return payload;
      });
    });
  }

  function field(label, hint) {
    var wrap = el("div", "field");
    var l = el("label", null, label);
    if (hint) l.appendChild(el("span", "hint", " " + hint));
    wrap.appendChild(l);
    return wrap;
  }

  function input(type, value, attrs) {
    var box = el("div", "inp");
    var node = el("input");
    node.type = type;
    if (value !== undefined && value !== null) node.value = value;
    Object.keys(attrs || {}).forEach(function (k) { node.setAttribute(k, attrs[k]); });
    box.appendChild(node);
    return { box: box, input: node };
  }

  function val(id) { return byId(id).value.trim(); }
  function num(id) { var n = parseInt(byId(id).value, 10); return isNaN(n) ? 0 : n; }

  /* ---------- state the page keeps ---------- */

  var state = null;    // the last /api/state payload
  var report = null;   // the last /api/report payload
  var activeTab = "report";

  function asOf() { return byId("asof").value || ""; }
  function asOfQuery() { var v = asOf(); return v ? "?asOf=" + encodeURIComponent(v) : ""; }

  function refresh() {
    return api("GET", "/api/state")
      .then(function (payload) { state = payload; return api("GET", "/api/report" + asOfQuery()); })
      .then(function (payload) { report = payload; drawAll(); })
      .catch(fail);
  }

  function afterWrite(payload) {
    // Every write handler that changes settings returns the whole state; the
    // row handlers return the row. Either way the report has to be redrawn,
    // so the simplest correct thing is to reload both.
    if (payload && payload.dataFile) state = payload;
    return refresh();
  }

  /* ---------- tabs ---------- */

  var tabs = Array.prototype.slice.call(document.querySelectorAll("[data-tab]"));

  function show(name) {
    activeTab = name;
    tabs.forEach(function (button) {
      var on = button.getAttribute("data-tab") === name;
      button.setAttribute("aria-pressed", on ? "true" : "false");
      var panel = byId("panel-" + button.getAttribute("data-tab"));
      if (panel) panel.hidden = !on;
    });
    flash("");
    if (name === "bundle") loadBundlePreview();
  }

  tabs.forEach(function (button) {
    button.addEventListener("click", function () { show(button.getAttribute("data-tab")); });
  });

  /* ---------- the draft stamp ---------- */

  function drawStamp() {
    var host = byId("draft-stamp");
    clear(host);
    if (!report) return;
    host.setAttribute("data-draft", report.draft ? "yes" : "no");
    host.appendChild(document.createTextNode(report.draft ? "DRAFT — NOT FOR SUBMISSION" : "CONFIRMED BY THE CENTRE"));
    if (report.draft && report.draftWhy && report.draftWhy.length) {
      host.appendChild(el("span", "why", "Because " + report.draftWhy.join("; and ") + "."));
    }
  }

  /* ---------- the gap report ---------- */

  function drawHeadline() {
    var host = byId("report-headline");
    clear(host);
    if (!report) return;

    var tone = "ok";
    if (!report.trLoaded || report.counts.noData > 0) tone = "warn";
    if (report.counts.blocking > 0) tone = "bad";

    var box = el("div", "verdict " + tone);
    box.appendChild(el("p", "k", "As of " + report.asOf));
    box.appendChild(el("p", "v", report.headline));
    box.appendChild(el("p", "sub", report.trStamp));
    host.appendChild(box);

    var counts = el("div", "counts");
    counts.appendChild(count(report.counts.blocking, "not shown met", "red"));
    counts.appendChild(count(report.counts.check, "to settle", "amber"));
    counts.appendChild(count(report.counts.noData, "nothing loaded", "grey"));
    host.appendChild(counts);
  }

  function count(n, label, tone) {
    var card = el("div", "c " + tone);
    card.appendChild(el("div", "n", n));
    card.appendChild(el("div", "l", label));
    return card;
  }

  function drawCoverage() {
    var host = byId("coverage");
    clear(host);
    if (!report) return;
    var grid = el("div", "cover");
    report.coverage.forEach(function (c) {
      var card = el("div", "cv" + (c.checked ? "" : " not"));
      card.appendChild(el("h4", null, areaLabel(c.area)));
      card.appendChild(el("div", "st", c.checked
        ? c.requirements + " requirement" + (c.requirements === 1 ? "" : "s") + " checked"
        : "NOT CHECKED"));
      if (c.note) card.appendChild(el("p", null, c.note));
      grid.appendChild(card);
    });
    host.appendChild(grid);
  }

  function areaLabel(area) {
    switch (area) {
      case "tr": return "Training Regulation";
      case "programme": return "Programme";
      case "equipment": return "Tools & equipment";
      case "trainers": return "Trainers";
      case "packet": return "Document packet";
      default: return area;
    }
  }

  function severityChip(severity) {
    if (severity === "blocking") return el("span", "chip red", "not shown met");
    if (severity === "check") return el("span", "chip amber", "to settle");
    return el("span", "chip grey", "nothing loaded");
  }

  function drawGaps() {
    var host = byId("gap-list");
    clear(host);
    if (!report) return;
    if (!report.gaps.length) {
      host.appendChild(el("p", "empty",
        "No gap was found against the requirements loaded here. Read the coverage above before taking that as a clean bill of health: a requirement nobody loaded cannot produce a gap."));
      return;
    }
    report.gaps.forEach(function (gap) {
      var card = el("div", "gap " + gap.severity);
      var head = el("div", "head");
      head.appendChild(el("span", "what", gap.what));
      head.appendChild(severityChip(gap.severity));
      head.appendChild(el("span", "chip", areaLabel(gap.area)));
      card.appendChild(head);
      if (gap.detail) card.appendChild(el("p", "detail", gap.detail));

      var dl = el("dl");
      dl.appendChild(el("dt", null, "The requirement this came from"));
      dl.appendChild(el("dd", null, gap.requirement));
      dl.appendChild(el("dt", null, "Where that requirement was read from"));
      var cite = el("dd", "cite", gap.basis.citation + (gap.basis.source ? " — " + gap.basis.source : ""));
      dl.appendChild(cite);
      dl.appendChild(el("dt", null, "Checked against the document?"));
      dl.appendChild(el("dd", null, gap.basis.verified
        ? "Yes — a named person has read this requirement back against the document."
        : "NOT VERIFIED — nobody has read this requirement back against the document it is printed in."));
      card.appendChild(dl);
      host.appendChild(card);
    });
  }

  /* ---------- the Training Regulation panel ---------- */

  function drawTR() {
    var stamp = byId("tr-stamp");
    clear(stamp);
    var tone = state.tr.confirmed ? "ok" : "warn";
    if (!state.trStamp || state.trStamp.indexOf("no Training Regulation") === 0) tone = "bad";
    var box = el("div", "verdict " + tone);
    box.appendChild(el("p", "k", "The data loaded here"));
    box.appendChild(el("p", "v", state.trStamp));
    if (state.hours && state.hours.missing > 0) {
      box.appendChild(el("p", "sub", "Nominal hours total " + state.hours.total +
        " — a PARTIAL total: " + state.hours.missing + " loaded unit(s) carry no hours."));
    } else if (state.tr.competencies && state.tr.competencies.length) {
      box.appendChild(el("p", "sub", "Nominal hours total " + state.hours.total + " across " +
        state.tr.competencies.length + " loaded unit(s) of competency."));
    }
    stamp.appendChild(box);

    byId("tr-qual").value = state.tr.qualification || "";
    byId("tr-code").value = state.tr.code || "";
    byId("tr-doc").value = (state.tr.source && state.tr.source.document) || "";
    byId("tr-ref").value = (state.tr.source && state.tr.source.reference) || "";
    byId("tr-prom").value = (state.tr.source && state.tr.source.promulgated) || "";
    byId("tr-by").value = (state.tr.source && state.tr.source.enteredBy) || "";
    byId("tr-on").value = (state.tr.source && state.tr.source.enteredOn) || "";
    byId("tr-notes").value = state.tr.notes || "";
    byId("tr-cfm-by").value = state.confirmations.trBy || "";
    byId("tr-cfm-on").value = state.confirmations.trOn || state.today;

    drawTable(byId("tr-competencies"), ["Code", "Unit of competency", "Grouping", "Hours", "Printed at", ""],
      state.tr.competencies || [], function (c, row, index) {
        row.appendChild(el("td", "mono", c.code || "—"));
        row.appendChild(el("td", null, c.title));
        row.appendChild(el("td", null, c.group || "—"));
        row.appendChild(el("td", "num", c.hours > 0 ? c.hours : "not recorded"));
        row.appendChild(el("td", "mono", c.citation || "not cited"));
        row.appendChild(removeCell("competencies", index));
      }, "No units of competency are loaded. The curriculum in the packet has nothing to be checked against.");

    drawTable(byId("tr-equipment"), ["Item", "Category", "The TR asks for", "Printed at", ""],
      state.tr.equipment || [], function (line, row, index) {
        var first = el("td", null, line.item);
        if (line.note) first.appendChild(el("span", "sub2", line.note));
        row.appendChild(first);
        row.appendChild(el("td", null, line.category || "—"));
        row.appendChild(el("td", "mono", line.per === "trainees"
          ? line.quantity + " " + line.unit + " per " + line.perTrainees + " trainees"
          : line.quantity + " " + line.unit + " per class"));
        row.appendChild(el("td", "mono", line.citation || "not cited"));
        row.appendChild(removeCell("equipment", index));
      }, "No tools, equipment or materials list is loaded. NOTHING is being checked here — that is not a finding that the shop has everything.");

    drawTable(byId("tr-trainerlines"), ["The requirement, as printed", "Printed at", ""],
      state.tr.trainerLines || [], function (line, row, index) {
        row.appendChild(el("td", null, line.text));
        row.appendChild(el("td", "mono", line.citation || "not cited"));
        row.appendChild(removeCell("trainerLines", index));
      }, "No trainer qualification requirements are loaded. NO REQUIREMENT is being checked — only the certificate dates.");
  }

  function drawTable(host, headings, rows, fill, emptyText) {
    clear(host);
    if (!rows.length) {
      host.appendChild(el("p", "empty", emptyText));
      return;
    }
    var wrap = el("div", "tablewrap");
    var table = el("table", "breakdown rows");
    var thead = el("thead");
    var hrow = el("tr");
    headings.forEach(function (h) { hrow.appendChild(el("th", h === "Hours" ? "num" : null, h)); });
    thead.appendChild(hrow);
    table.appendChild(thead);
    var tbody = el("tbody");
    rows.forEach(function (item, index) {
      var row = el("tr");
      fill(item, row, index);
      tbody.appendChild(row);
    });
    table.appendChild(tbody);
    wrap.appendChild(table);
    host.appendChild(wrap);
  }

  function removeCell(listName, index) {
    var cell = el("td", "acts");
    var button = el("button", "danger", "Remove");
    button.type = "button";
    button.addEventListener("click", function () {
      var tr = cloneTR();
      tr[listName].splice(index, 1);
      saveTR(tr, "Line removed. The TR data now needs reading back against the document again.");
    });
    cell.appendChild(button);
    return cell;
  }

  // cloneTR takes the loaded TR apart from its confirmation, which the Go side
  // clears on every load anyway: changing the data invalidates having checked it.
  function cloneTR() {
    return JSON.parse(JSON.stringify({
      qualification: state.tr.qualification || "",
      code: state.tr.code || "",
      source: state.tr.source || { document: "", reference: "", promulgated: "", enteredBy: "", enteredOn: "" },
      competencies: state.tr.competencies || [],
      equipment: state.tr.equipment || [],
      trainerLines: state.tr.trainerLines || [],
      notes: state.tr.notes || "",
      confirmed: false, confirmedBy: "", confirmedOn: ""
    }));
  }

  function saveTR(tr, message) {
    return api("POST", "/api/tr", tr)
      .then(function (payload) { flash(message || "Saved.", "ok"); return afterWrite(payload); })
      .catch(fail);
  }

  byId("tr-form").addEventListener("submit", function (event) {
    event.preventDefault();
    var tr = cloneTR();
    tr.qualification = val("tr-qual");
    tr.code = val("tr-code");
    tr.source = {
      document: val("tr-doc"), reference: val("tr-ref"), promulgated: val("tr-prom"),
      enteredBy: val("tr-by"), enteredOn: byId("tr-on").value || ""
    };
    tr.notes = val("tr-notes");
    saveTR(tr, "TR details saved. Nothing about the document itself has been verified yet.");
  });

  byId("comp-form").addEventListener("submit", function (event) {
    event.preventDefault();
    var tr = cloneTR();
    tr.competencies.push({
      code: val("c-code"), title: val("c-title"), group: val("c-group"),
      hours: num("c-hours"), citation: val("c-cite")
    });
    saveTR(tr, "Unit of competency added.").then(function () { byId("comp-form").reset(); });
  });

  byId("equip-form").addEventListener("submit", function (event) {
    event.preventDefault();
    var tr = cloneTR();
    tr.equipment.push({
      id: "", item: val("e-item"), category: byId("e-category").value,
      quantity: val("e-qty") || "0", unit: val("e-unit") || "unit",
      per: byId("e-per").value, perTrainees: byId("e-per").value === "trainees" ? num("e-pertrainees") : 0,
      citation: val("e-cite"), note: val("e-note")
    });
    saveTR(tr, "Tools and equipment line added.").then(function () { byId("equip-form").reset(); });
  });

  byId("tline-form").addEventListener("submit", function (event) {
    event.preventDefault();
    var tr = cloneTR();
    tr.trainerLines.push({ id: "", text: val("tl-text"), citation: val("tl-cite") });
    saveTR(tr, "Trainer requirement added.").then(function () { byId("tline-form").reset(); });
  });

  byId("tr-confirm").addEventListener("click", function () {
    api("PUT", "/api/tr/confirm", { confirmed: true, by: val("tr-cfm-by"), on: byId("tr-cfm-on").value || "" })
      .then(function (payload) { flash("Recorded as read back against the document.", "ok"); return afterWrite(payload); })
      .catch(fail);
  });

  byId("tr-unconfirm").addEventListener("click", function () {
    api("PUT", "/api/tr/confirm", { confirmed: false, by: "", on: "" })
      .then(function (payload) { flash("Confirmation withdrawn. Everything is a draft again.", "ok"); return afterWrite(payload); })
      .catch(fail);
  });

  byId("tr-load").addEventListener("click", function () {
    var file = byId("tr-file").files[0];
    if (!file) { flash("Choose a TR file first.", "bad"); return; }
    file.text().then(function (text) {
      var parsed;
      try { parsed = JSON.parse(text); } catch (err) {
        throw new Error("that file is not valid JSON: " + err.message);
      }
      return saveTR(parsed, "TR data loaded from the file. Nobody has read it back against the document yet.");
    }).catch(fail);
  });

  byId("e-per").addEventListener("change", function () {
    byId("e-pertrainees").disabled = byId("e-per").value !== "trainees";
  });

  /* ---------- programme and trainers ---------- */

  function drawProgramme() {
    byId("p-qual").value = state.programme.qualification || "";
    byId("p-class").value = state.programme.classSize || "";
    byId("p-submit").value = state.programme.submitOn || "";
    byId("p-starts").value = state.programme.startsOn || "";
    byId("p-ends").value = state.programme.endsOn || "";
    byId("p-note").value = state.programme.note || "";

    var meets = byId("t-meets");
    clear(meets);
    if (!state.tr.trainerLines || !state.tr.trainerLines.length) {
      meets.appendChild(el("p", "empty",
        "No trainer requirements are loaded from the TR, so there is nothing to put a trainer forward for. Load them under Training Regulation."));
    } else {
      var grid = el("div", "meets");
      state.tr.trainerLines.forEach(function (line) {
        var label = el("label");
        var box = el("input");
        box.type = "checkbox";
        box.value = line.id;
        box.setAttribute("data-meets", "1");
        label.appendChild(box);
        label.appendChild(document.createTextNode(line.text));
        grid.appendChild(label);
      });
      meets.appendChild(grid);
    }

    var host = byId("trainer-list");
    clear(host);
    if (!state.trainers.length) {
      host.appendChild(el("p", "empty", "No trainers are on this programme's register. No certificate dates have been checked, because there are none here to check."));
      return;
    }
    state.trainers.forEach(function (t) {
      var card = el("div", "doc " + (t.nttcValidUntil ? "prepared" : "missing"));
      var head = el("h4", null, t.name);
      head.appendChild(el("span", "chip" + (t.nttcNumber ? "" : " red"), t.nttcNumber || "no NTTC number"));
      head.appendChild(el("span", "chip" + (t.nttcValidUntil ? "" : " red"),
        t.nttcValidUntil ? "valid until " + t.nttcValidUntil : "no expiry recorded"));
      card.appendChild(head);

      var bits = [];
      if (t.nttcQualification) bits.push("NTTC in " + t.nttcQualification);
      if (t.nttcIssuedOn) bits.push("issued " + t.nttcIssuedOn);
      var forward = (t.meets || []).map(function (id) {
        var found = (state.tr.trainerLines || []).filter(function (l) { return l.id === id; })[0];
        return found ? found.text : id;
      });
      bits.push(forward.length ? "put forward for: " + forward.join(" · ") : "NOT put forward for any requirement");
      if (t.assertedBy) bits.push("asserted by " + t.assertedBy + (t.assertedOn ? " on " + t.assertedOn : ""));
      if (t.note) bits.push(t.note);
      card.appendChild(el("p", "meta", bits.join(" — ")));

      var row = el("div", "btnrow");
      var edit = el("button", "rowbtn", "Load into the form");
      edit.type = "button";
      edit.addEventListener("click", function () { fillTrainerForm(t); });
      var drop = el("button", "rowbtn", "Remove");
      drop.type = "button";
      drop.addEventListener("click", function () {
        api("DELETE", "/api/trainer?id=" + encodeURIComponent(t.id))
          .then(function () { flash("Trainer removed.", "ok"); return refresh(); })
          .catch(fail);
      });
      row.appendChild(edit);
      row.appendChild(drop);
      card.appendChild(row);
      host.appendChild(card);
    });
  }

  function fillTrainerForm(t) {
    byId("t-name").value = t.name || "";
    byId("t-number").value = t.nttcNumber || "";
    byId("t-qual").value = t.nttcQualification || "";
    byId("t-issued").value = t.nttcIssuedOn || "";
    byId("t-until").value = t.nttcValidUntil || "";
    byId("t-asserted-by").value = t.assertedBy || "";
    byId("t-asserted-on").value = t.assertedOn || "";
    byId("t-note").value = t.note || "";
    Array.prototype.slice.call(document.querySelectorAll("[data-meets]")).forEach(function (box) {
      box.checked = (t.meets || []).indexOf(box.value) >= 0;
    });
    flash("Loaded " + t.name + " into the form. Saving the same name updates that trainer.", "ok");
  }

  byId("prog-form").addEventListener("submit", function (event) {
    event.preventDefault();
    api("PUT", "/api/programme", {
      qualification: val("p-qual"), classSize: num("p-class"),
      submitOn: byId("p-submit").value || "", startsOn: byId("p-starts").value || "",
      endsOn: byId("p-ends").value || "", note: val("p-note")
    }).then(function (payload) { flash("Programme saved.", "ok"); return afterWrite(payload); }).catch(fail);
  });

  byId("trainer-form").addEventListener("submit", function (event) {
    event.preventDefault();
    var meets = Array.prototype.slice.call(document.querySelectorAll("[data-meets]"))
      .filter(function (box) { return box.checked; })
      .map(function (box) { return box.value; });
    api("PUT", "/api/trainer", {
      id: "", name: val("t-name"), nttcNumber: val("t-number"), nttcQualification: val("t-qual"),
      nttcIssuedOn: byId("t-issued").value || "", nttcValidUntil: byId("t-until").value || "",
      meets: meets, assertedBy: val("t-asserted-by"), assertedOn: byId("t-asserted-on").value || "",
      note: val("t-note")
    }).then(function () {
      flash("Trainer saved.", "ok");
      byId("trainer-form").reset();
      return refresh();
    }).catch(fail);
  });

  /* ---------- tools and equipment counts ---------- */

  function drawCounts() {
    var host = byId("equip-counts");
    clear(host);
    if (!state.tr.equipment || !state.tr.equipment.length) {
      host.appendChild(el("p", "empty",
        "No tools, equipment or materials list is loaded from the TR, so there is nothing to count against. NOTHING is being checked here — that is not a finding that the shop has everything it needs. Load the TR's list under Training Regulation."));
      return;
    }
    if (!state.programme.classSize) {
      host.appendChild(el("p", "empty",
        "The trainees per class is not recorded, so no per-trainee ratio can be worked out. Set it under Programme & trainers."));
    }

    state.tr.equipment.forEach(function (line) {
      var counted = (state.onHand || []).filter(function (c) { return c.lineId === line.id; })[0];
      var gap = (report ? report.gaps : []).filter(function (g) {
        return g.area === "equipment" && g.ref === line.id;
      })[0];

      var tone = gap ? (gap.severity === "blocking" ? "short" : "unknown") : (counted ? "met" : "unknown");
      var card = el("div", "countrow " + tone);
      var head = el("h4", null, line.item);
      head.appendChild(el("span", "chip", line.category || "equipment"));
      if (gap) head.appendChild(severityChip(gap.severity));
      else if (counted) head.appendChild(el("span", "chip ok", "met by the count"));
      card.appendChild(head);

      card.appendChild(el("p", "req", "The TR asks for: " + (line.per === "trainees"
        ? line.quantity + " " + line.unit + " per " + line.perTrainees + " trainees"
        : line.quantity + " " + line.unit + " per class")));
      if (gap) card.appendChild(el("p", "how", gap.detail));

      var inputs = el("div", "inputs");
      var qty = field("Counted", "in " + line.unit);
      var qtyInput = input("text", counted ? counted.quantity : "", { placeholder: "0" });
      qty.appendChild(qtyInput.box);
      var unit = field("Unit", "the TR's own");
      var unitInput = input("text", counted ? counted.unit : line.unit, {});
      unit.appendChild(unitInput.box);
      var place = field("Where it is", "optional");
      var placeInput = input("text", counted ? counted.location : "", {});
      place.appendChild(placeInput.box);
      var who = field("Counted by", "");
      var whoInput = input("text", counted ? counted.countedBy : "", {});
      who.appendChild(whoInput.box);
      var when = field("Counted on", "");
      var whenInput = input("date", counted ? counted.countedOn : state.today, {});
      when.appendChild(whenInput.box);

      var save = el("button", "btn primary", "Save");
      save.type = "button";
      save.addEventListener("click", function () {
        api("PUT", "/api/onhand", {
          lineId: line.id, quantity: qtyInput.input.value.trim() || "0",
          unit: unitInput.input.value.trim() || line.unit,
          location: placeInput.input.value.trim(), countedBy: whoInput.input.value.trim(),
          countedOn: whenInput.input.value || "", note: counted ? counted.note : ""
        }).then(function () { flash("Count saved for " + line.item + ".", "ok"); return refresh(); })
          .catch(fail);
      });

      inputs.appendChild(qty);
      inputs.appendChild(unit);
      inputs.appendChild(place);
      inputs.appendChild(who);
      inputs.appendChild(when);
      inputs.appendChild(save);
      card.appendChild(inputs);

      card.appendChild(el("p", "cite", "From the TR: " + (line.citation || "no section was cited when this line was entered") +
        (counted ? "" : " · nothing counted against this line yet")));
      host.appendChild(card);
    });
  }

  /* ---------- the document packet ---------- */

  function drawPacket() {
    var notice = byId("packet-notice");
    clear(notice);
    notice.appendChild(el("p", null, state.layoutNotice));
    notice.appendChild(el("p", null, state.confirmations.packet
      ? "Checked against the office's own list by " + state.confirmations.packetBy +
        (state.confirmations.packetOn ? " on " + state.confirmations.packetOn : "") + "."
      : "NOT yet checked against your own TESDA office's list. Everything this tool prints is stamped DRAFT until it is."));

    byId("k-cfm-by").value = state.confirmations.packetBy || "";
    byId("k-cfm-on").value = state.confirmations.packetOn || state.today;

    var folders = byId("k-folder");
    clear(folders);
    state.layout.forEach(function (f) {
      var option = el("option", null, f.path);
      option.value = f.path;
      folders.appendChild(option);
    });

    var host = byId("packet-list");
    clear(host);
    if (!state.packet.length) {
      host.appendChild(el("p", "empty", "The document list is empty. Nothing is being checked. Put the documents your TESDA office is asking for on the list."));
      return;
    }
    state.packet.forEach(function (item) {
      var card = el("div", "doc " + item.state);
      var head = el("h4", null, item.title);
      head.appendChild(el("span", "chip" + (item.state === "prepared" ? " ok" : " red"), item.state));
      head.appendChild(el("span", "chip", item.folder));
      head.appendChild(el("span", "chip" + (item.basis === "tool" ? " amber" : ""),
        item.basis === "tool" ? "this tool's own working list" : "added by this centre"));
      card.appendChild(head);
      card.appendChild(el("p", "meta", item.state === "prepared"
        ? "Kept at " + item.reference + (item.preparedBy ? " — recorded by " + item.preparedBy : "") +
          (item.preparedOn ? " on " + item.preparedOn : "")
        : "Not gathered. Nothing is ever uploaded into this tool — record where the document is kept."));

      var inputs = el("div", "inputs");
      var ref = field("Where the document is kept", "a path or a note in your own words");
      var refInput = input("text", item.reference || "", { placeholder: "binders/utpras/…" });
      ref.appendChild(refInput.box);
      var who = field("Recorded by", "");
      var whoInput = input("text", item.preparedBy || "", {});
      who.appendChild(whoInput.box);
      var when = field("On", "");
      var whenInput = input("date", item.preparedOn || state.today, {});
      when.appendChild(whenInput.box);

      var toggle = el("button", "btn " + (item.state === "prepared" ? "ghost" : "primary"),
        item.state === "prepared" ? "Mark not gathered" : "Mark prepared");
      toggle.type = "button";
      toggle.addEventListener("click", function () {
        api("PUT", "/api/packet", {
          id: item.id, title: item.title, basis: item.basis, folder: item.folder,
          state: item.state === "prepared" ? "missing" : "prepared",
          reference: refInput.input.value.trim(), preparedBy: whoInput.input.value.trim(),
          preparedOn: whenInput.input.value || "", note: item.note || ""
        }).then(function () { flash("Saved.", "ok"); return refresh(); }).catch(fail);
      });

      var drop = el("button", "btn ghost", "Remove");
      drop.type = "button";
      drop.addEventListener("click", function () {
        api("DELETE", "/api/packet?id=" + encodeURIComponent(item.id))
          .then(function () { flash("Removed from the list.", "ok"); return refresh(); })
          .catch(fail);
      });

      inputs.appendChild(ref);
      inputs.appendChild(who);
      inputs.appendChild(when);
      inputs.appendChild(toggle);
      inputs.appendChild(drop);
      card.appendChild(inputs);
      host.appendChild(card);
    });
  }

  byId("packet-form").addEventListener("submit", function (event) {
    event.preventDefault();
    api("PUT", "/api/packet", {
      id: "", title: val("k-title"), basis: "centre", folder: byId("k-folder").value,
      state: "missing", reference: "", preparedBy: "", preparedOn: "", note: val("k-note")
    }).then(function () {
      flash("Added to the list.", "ok");
      byId("packet-form").reset();
      return refresh();
    }).catch(fail);
  });

  byId("packet-confirm").addEventListener("click", function () {
    api("PUT", "/api/packet/confirm", { confirmed: true, by: val("k-cfm-by"), on: byId("k-cfm-on").value || "" })
      .then(function (payload) { flash("Recorded as checked against the office's own list.", "ok"); return afterWrite(payload); })
      .catch(fail);
  });

  byId("packet-unconfirm").addEventListener("click", function () {
    api("PUT", "/api/packet/confirm", { confirmed: false, by: "", on: "" })
      .then(function (payload) { flash("Confirmation withdrawn. Everything is a draft again.", "ok"); return afterWrite(payload); })
      .catch(fail);
  });

  /* ---------- the bundle ---------- */

  function drawBundle() {
    var notice = byId("bundle-notice");
    clear(notice);
    notice.appendChild(el("p", null, state.layoutNotice));
    notice.appendChild(el("p", null,
      "The layout below is held in one file of this tool's source (internal/utpras/bundle.go) so that when you find out what your own office wants, there is exactly one place to change it."));

    byId("bundle-download").setAttribute("href", "api/bundle.txt" + asOfQuery());

    var host = byId("bundle-layout");
    clear(host);
    var list = el("ul", "layout");
    state.layout.forEach(function (folder) {
      var item = el("li");
      item.appendChild(el("span", "p", folder.path + "/"));
      item.appendChild(el("p", null, folder.purpose));
      list.appendChild(item);
    });
    host.appendChild(list);
  }

  function loadBundlePreview() {
    api("GET", "/api/bundle.txt" + asOfQuery())
      .then(function (text) { byId("bundle-preview").textContent = text; })
      .catch(fail);
  }

  byId("bundle-print").addEventListener("click", function () { window.print(); });

  /* ---------- the centre ---------- */

  function drawCentre() {
    byId("b-name").value = state.centre.name || "";
    byId("b-registrar").value = state.centre.registrar || "";
    byId("b-address").value = state.centre.address || "";
    byId("b-office").value = state.centre.office || "";
    byId("data-file").textContent = state.dataFile;
    byId("data-file-full").textContent = state.dataFile;
  }

  byId("centre-form").addEventListener("submit", function (event) {
    event.preventDefault();
    api("PUT", "/api/centre", {
      name: val("b-name"), address: val("b-address"),
      office: val("b-office"), registrar: val("b-registrar")
    }).then(function (payload) { flash("Centre saved.", "ok"); return afterWrite(payload); }).catch(fail);
  });

  /* ---------- draw everything ---------- */

  function drawAll() {
    if (!state) return;
    drawStamp();
    drawHeadline();
    drawCoverage();
    drawGaps();
    drawTR();
    drawProgramme();
    drawCounts();
    drawPacket();
    drawBundle();
    drawCentre();
    if (activeTab === "bundle") loadBundlePreview();
  }

  /* ---------- boot ---------- */

  byId("asof").addEventListener("change", function () { refresh(); });
  byId("e-pertrainees").disabled = byId("e-per").value !== "trainees";
  show("report");
  refresh();
})();
