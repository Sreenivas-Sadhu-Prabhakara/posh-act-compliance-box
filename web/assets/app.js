/* PoSH Act Compliance Box — the local interface.
 *
 * It talks only to /api on the same loopback address this page came from.
 * Nothing is sent anywhere else and no script is loaded from anywhere else.
 *
 * Everything the user typed is put into the page with textContent, never with
 * innerHTML. The data here is a confidential register and a stray angle
 * bracket in a case reference must not become markup.
 */
(function () {
  "use strict";

  var state = null;
  var currentDoc = "ic-order";

  function $(id) { return document.getElementById(id); }

  function el(tag, className, text) {
    var node = document.createElement(tag);
    if (className) { node.className = className; }
    if (text !== undefined && text !== null) { node.textContent = String(text); }
    return node;
  }

  function clear(node) { while (node.firstChild) { node.removeChild(node.firstChild); } }

  function flash(message, level) {
    var box = $("flash");
    box.textContent = message;
    box.hidden = !message;
    if (level) { box.setAttribute("data-level", level); } else { box.removeAttribute("data-level"); }
  }

  function api(method, path, body) {
    var options = { method: method, headers: { "Accept": "application/json" } };
    if (body !== undefined) {
      options.headers["Content-Type"] = "application/json";
      options.body = JSON.stringify(body);
    }
    return fetch(path, options).then(function (response) {
      var type = response.headers.get("Content-Type") || "";
      if (type.indexOf("application/json") === -1) {
        return response.text().then(function (text) {
          if (!response.ok) { throw new Error(text || ("HTTP " + response.status)); }
          return text;
        });
      }
      return response.json().then(function (payload) {
        if (!response.ok) { throw new Error(payload && payload.error ? payload.error : ("HTTP " + response.status)); }
        return payload;
      });
    });
  }

  function fail(err) { flash(err && err.message ? err.message : String(err), "bad"); }

  function asOf() { return $("asof").value || ""; }
  function query(extra) {
    var parts = [];
    if (asOf()) { parts.push("asOf=" + encodeURIComponent(asOf())); }
    if (extra) { parts.push(extra); }
    return parts.length ? "?" + parts.join("&") : "";
  }

  function yesNo(select) { return select.value === "yes"; }
  function setYesNo(select, value) { select.value = value ? "yes" : "no"; }
  function num(input) { var n = parseInt(input.value, 10); return isNaN(n) ? 0 : n; }

  /* ---------- tabs ---------- */

  var panels = ["committee", "register", "case", "documents", "annual", "awareness", "settings"];

  function showTab(name) {
    panels.forEach(function (panel) { $("panel-" + panel).hidden = panel !== name; });
    Array.prototype.forEach.call(document.querySelectorAll(".tabs button"), function (button) {
      button.setAttribute("aria-pressed", button.getAttribute("data-tab") === name ? "true" : "false");
    });
    if (name === "documents") { loadDocument(); }
    if (name === "annual") { loadAnnual(); }
  }

  /* ---------- state ---------- */

  function applyState(payload) {
    state = payload;
    $("data-file").textContent = payload.dataFile;
    $("data-file-2").textContent = payload.dataFile;
    if (!$("asof").value) { $("asof").value = payload.today; }
    if (!$("a-year").value) { $("a-year").value = Number(String(payload.today).slice(0, 4)) - 1; }
    $("workers").value = payload.workplace.workers || 0;

    var w = payload.workplace;
    $("s-name").value = w.name || "";
    $("s-unit").value = w.unit || "";
    $("s-address").value = w.address || "";
    $("s-district").value = w.district || "";
    $("s-do").value = w.districtOfficer || "";
    $("s-signatory").value = w.signatory || "";
    $("s-post").value = w.signatoryPost || "";
    $("s-order-ref").value = w.icOrderRef || "";
    $("s-order-on").value = w.icOrderOn || "";
    $("s-policy-on").value = w.policyAdoptedOn || "";
    $("s-shebox-on").value = w.sheBoxOn || "";
    $("s-shebox-ref").value = w.sheBoxRef || "";

    drawMembers();
    drawAwareness();
    drawParams();
    return refreshViews();
  }

  function loadState() { return api("GET", "/api/state").then(applyState).catch(fail); }

  function refreshViews() {
    return Promise.all([loadCommittee(), loadBoard()]).then(function () {
      if (!$("panel-documents").hidden) { loadDocument(); }
      if (!$("panel-annual").hidden) { loadAnnual(); }
    });
  }

  /* ---------- the Internal Committee ---------- */

  function loadCommittee() {
    return api("GET", "/api/committee" + query()).then(function (check) {
      var box = $("committee-verdict");
      clear(box);
      var card = el("div", "verdict " + (check.compliant ? "good" : "bad"));
      var headline;
      if (!check.required && check.seated.length === 0) {
        headline = "No Internal Committee is mandatory at " + check.workers + " workers";
      } else if (check.compliant) {
        headline = "Properly constituted on this date, so far as this tool can check";
      } else {
        headline = "Not properly constituted on this date";
      }
      card.appendChild(el("div", "v", headline));
      card.appendChild(el("div", "sub", check.seated.length + " Member(s) seated · " + check.workers +
        " worker(s) recorded" + (check.localCommittee ? " · a complaint would go to the Local Committee" : "")));
      box.appendChild(card);

      var list = $("committee-findings");
      clear(list);
      check.findings.forEach(function (finding) {
        var row = el("div", "finding " + finding.severity);
        row.appendChild(el("div", "t", finding.title));
        row.appendChild(el("div", "d", finding.detail));
        if (finding.provision) { row.appendChild(el("div", "p", finding.provision)); }
        list.appendChild(row);
      });
      drawMembers(check.seated);
    }).catch(fail);
  }

  function drawMembers(seated) {
    if (!state) { return; }
    var seatedNames = {};
    (seated || []).forEach(function (m) { seatedNames[m.name] = true; });
    var body = $("members-table").querySelector("tbody");
    clear(body);
    state.members.forEach(function (m) {
      var row = document.createElement("tr");
      row.appendChild(el("td", null, m.role === "presiding" ? "Presiding Officer" :
        m.role === "external" ? "Member (external)" : "Member (employee)"));
      row.appendChild(el("td", null, m.name));
      row.appendChild(el("td", null, m.designation || m.organisation || "—"));
      row.appendChild(el("td", null, m.woman ? "Yes" : "No"));
      row.appendChild(el("td", null, m.nominatedOn || "—"));
      row.appendChild(el("td", null, m.termEndsOn || "the longest the Act allows"));
      var actions = document.createElement("td");
      var edit = el("button", null, "Edit");
      edit.type = "button";
      edit.addEventListener("click", function () { fillMember(m); });
      var remove = el("button", null, "Delete");
      remove.type = "button";
      remove.addEventListener("click", function () {
        api("DELETE", "/api/member?name=" + encodeURIComponent(m.name))
          .then(applyState).then(function () { flash("Removed " + m.name + " from the Committee.", "ok"); })
          .catch(fail);
      });
      actions.appendChild(edit);
      actions.appendChild(document.createTextNode(" "));
      actions.appendChild(remove);
      row.appendChild(actions);
      body.appendChild(row);
    });
    $("members-empty").hidden = state.members.length > 0;
    $("members-table").hidden = state.members.length === 0;
  }

  function fillMember(m) {
    $("m-name").value = m.name || "";
    $("m-role").value = m.role || "employee";
    $("m-designation").value = m.designation || "";
    $("m-organisation").value = m.organisation || "";
    $("m-email").value = m.email || "";
    $("m-phone").value = m.phone || "";
    $("m-nominated").value = m.nominatedOn || "";
    $("m-term").value = m.termEndsOn || "";
    setYesNo($("m-woman"), m.woman);
    flash("Editing " + m.name + ". Saving replaces that Member.", null);
  }

  function saveMember() {
    api("PUT", "/api/member", {
      name: $("m-name").value,
      role: $("m-role").value,
      designation: $("m-designation").value,
      woman: yesNo($("m-woman")),
      organisation: $("m-organisation").value,
      email: $("m-email").value,
      phone: $("m-phone").value,
      nominatedOn: $("m-nominated").value,
      termEndsOn: $("m-term").value,
      notes: ""
    }).then(applyState).then(function () { flash("Saved.", "ok"); }).catch(fail);
  }

  /* ---------- the case register ---------- */

  var clockClass = { overdue: "red", "due-soon": "amber", running: "green", done: "green", waiting: "", "not-due": "" };

  function clockWhen(clock) {
    if (clock.state === "waiting") { return "waiting on " + clock.fromLabel; }
    if (clock.state === "done") {
      return "done " + clock.doneOn + (clock.lateBy > 0 ? " — " + clock.lateBy + " day(s) late" : " — in time");
    }
    if (clock.daysLeft < 0) { return "due " + clock.due + " — " + (-clock.daysLeft) + " day(s) overdue"; }
    return "due " + clock.due + " — " + clock.daysLeft + " day(s)";
  }

  function loadBoard() {
    return api("GET", "/api/board" + query()).then(function (payload) {
      var counts = $("board-counts");
      clear(counts);
      [["Cases", payload.counts.cases, ""], ["Open", payload.counts.open, ""],
       ["With an overdue step", payload.counts.overdue, "red"],
       ["Open past the inquiry period", payload.counts.beyondInquiry, "amber"],
       ["Closed", payload.counts.closed, "green"]].forEach(function (triple) {
        var card = el("div", "c " + triple[2]);
        card.appendChild(el("div", "n", triple[1]));
        card.appendChild(el("div", "l", triple[0]));
        counts.appendChild(card);
      });

      var board = $("board");
      clear(board);
      payload.rows.forEach(function (row) { board.appendChild(caseCard(row)); });
      $("board-empty").hidden = payload.rows.length > 0;
    }).catch(fail);
  }

  function caseCard(row) {
    var card = el("div", "casecard" + (row.overdue > 0 ? " red" : ""));
    var head = el("div", "head");
    head.appendChild(el("span", "ref", row.case.ref));
    head.appendChild(el("span", "chip " + (row.case.outcome === "pending" ? "amber" : "green"), outcomeLabel(row.case.outcome)));
    head.appendChild(el("span", "meta", "received " + row.case.receivedOn + " · open " + row.daysOpen + " day(s)" +
      (row.case.category ? " · " + row.case.category : "")));
    var edit = el("button", null, "Edit");
    edit.type = "button";
    edit.addEventListener("click", function () { fillCase(row.case); showTab("case"); });
    head.appendChild(edit);
    card.appendChild(head);

    if (row.case.route === "local") {
      card.appendChild(el("p", "limitation", "With the Local Committee" +
        (row.case.againstEmployer ? ", the complaint being against the employer." : ".")));
    }
    if (row.limitationKnown && !row.withinLimitation) {
      card.appendChild(el("p", "limitation", "The complaint reached the Committee after the period section 9(1) allows, which ran to " +
        row.limitationEndsOn + ". The Committee may extend it for reasons recorded in writing; that is its decision, not this tool's."));
    }
    if (row.beyondInquiryPeriod) {
      card.appendChild(el("p", "limitation", "Open longer than the inquiry period. This case is the figure the annual report reports."));
    }
    if (row.next) {
      var next = el("p", "next");
      next.appendChild(document.createTextNode("Next: "));
      next.appendChild(el("b", null, row.next.name));
      next.appendChild(document.createTextNode(" — " + clockWhen(row.next)));
      card.appendChild(next);
    }

    var clocks = el("div", "clocks");
    row.clocks.forEach(function (clock) {
      var line = el("div", "clockrow");
      var name = el("div", "n", clock.name);
      if (clock.provision) { name.appendChild(el("span", "prov", clock.provision)); }
      // The note is where the tool admits what it is assuming — which day a
      // period starts on, whose deadline it is. It belongs on the clock, not
      // in a manual nobody opens.
      if (clock.note) { name.appendChild(el("span", "nt", clock.note)); }
      line.appendChild(name);
      var when = el("div", "when");
      when.appendChild(el("span", "chip " + (clockClass[clock.state] || ""), clockWhen(clock)));
      line.appendChild(when);
      clocks.appendChild(line);
    });
    card.appendChild(clocks);
    return card;
  }

  function outcomeLabel(outcome) {
    return {
      pending: "Pending", settled: "Settled by conciliation", upheld: "Proved; recommendation made",
      "not-proved": "Not proved", withdrawn: "Withdrawn", transferred: "To the Local Committee"
    }[outcome] || outcome;
  }

  function fillCase(c) {
    $("c-ref").value = c.ref || "";
    $("c-received").value = c.receivedOn || "";
    $("c-incident").value = c.incidentOn || "";
    setYesNo($("c-series"), c.series);
    $("c-route").value = c.route || "inquiry";
    setYesNo($("c-against"), c.againstEmployer);
    $("c-category").value = c.category || "";
    $("c-ext-on").value = c.extensionGrantedOn || "";
    $("c-ext-why").value = c.extensionReason || "";
    $("c-copy").value = c.copyToRespondentOn || "";
    $("c-reply").value = c.respondentReplyOn || "";
    $("c-hearings").value = c.hearings || 0;
    $("c-interim-on").value = c.interimReliefOn || "";
    $("c-interim").value = c.interimRelief || "";
    $("c-settlement").value = c.settlementRecordedOn || "";
    $("c-inquiry").value = c.inquiryCompletedOn || "";
    $("c-report").value = c.reportToEmployerOn || "";
    $("c-acted").value = c.employerActedOn || "";
    $("c-outcome").value = c.outcome || "pending";
    $("c-closed").value = c.closedOn || "";
    $("c-appealed").value = c.appealedOn || "";
    $("c-action").value = c.actionTaken || "";
    $("c-notes").value = c.notes || "";
    flash("Editing " + c.ref + ". Saving replaces that case.", null);
  }

  function clearCase() {
    ["c-ref", "c-received", "c-incident", "c-category", "c-ext-on", "c-ext-why", "c-copy", "c-reply",
     "c-interim-on", "c-interim", "c-settlement", "c-inquiry", "c-report", "c-acted", "c-closed",
     "c-appealed", "c-action", "c-notes"].forEach(function (id) { $(id).value = ""; });
    $("c-hearings").value = 0;
    $("c-series").value = "no";
    $("c-against").value = "no";
    $("c-route").value = "inquiry";
    $("c-outcome").value = "pending";
    flash("", null);
  }

  function saveCase() {
    api("PUT", "/api/case", {
      ref: $("c-ref").value,
      receivedOn: $("c-received").value,
      incidentOn: $("c-incident").value,
      series: yesNo($("c-series")),
      extensionGrantedOn: $("c-ext-on").value,
      extensionReason: $("c-ext-why").value,
      route: $("c-route").value,
      againstEmployer: yesNo($("c-against")),
      category: $("c-category").value,
      copyToRespondentOn: $("c-copy").value,
      respondentReplyOn: $("c-reply").value,
      interimReliefOn: $("c-interim-on").value,
      interimRelief: $("c-interim").value,
      hearings: num($("c-hearings")),
      inquiryCompletedOn: $("c-inquiry").value,
      reportToEmployerOn: $("c-report").value,
      settlementRecordedOn: $("c-settlement").value,
      employerActedOn: $("c-acted").value,
      outcome: $("c-outcome").value,
      actionTaken: $("c-action").value,
      closedOn: $("c-closed").value,
      appealedOn: $("c-appealed").value,
      notes: $("c-notes").value
    }).then(applyState).then(function () { flash("Saved.", "ok"); showTab("register"); }).catch(fail);
  }

  /* ---------- documents ---------- */

  function loadDocument() {
    var path = "/api/document" + query("kind=" + encodeURIComponent(currentDoc));
    $("doc-download").href = path + "&download=1";
    return api("GET", path).then(function (text) {
      $("doc-text").textContent = text;
    }).catch(function (err) { $("doc-text").textContent = ""; fail(err); });
  }

  /* ---------- the annual report ---------- */

  function loadAnnual() {
    var year = $("a-year").value || "";
    var yearPart = year ? "&year=" + encodeURIComponent(year) : "";
    $("a-download").href = "/api/document?kind=annual&download=1" + yearPart;
    return api("GET", "/api/annual" + (year ? "?year=" + encodeURIComponent(year) : "")).then(function (a) {
      $("a-due").textContent = a.dueOn + " — your own setting; no provision this tool is sure of fixes a date, so check current rules";
      var box = $("annual-figures");
      clear(box);
      var table = el("table", "figures");
      var body = document.createElement("tbody");
      [["(a) Complaints of sexual harassment received in the year", a.received, ""],
       ["(b) Complaints disposed of during the year", a.disposed, ""],
       ["(c) Cases pending more than the inquiry period at the year end", a.pendingBeyondInquiryPeriod, ""],
       ["(d) Workshops or awareness programmes carried out", a.workshops, ""],
       ["(e) Nature of the action taken by the employer", a.actionsTaken.length ? a.actionsTaken.join("; ") : "—", "text"],
       ["Carried into the year (not part of (a)–(e))", a.carriedIn, "aside"],
       ["Open at the year end (not part of (a)–(e))", a.pendingTotal, "aside"],
       ["Attendance at the programmes (not part of (a)–(e))", a.workshopParticipants, "aside"]
      ].forEach(function (triple) {
        var row = document.createElement("tr");
        if (triple[2] === "aside") { row.className = "aside"; }
        row.appendChild(el("th", null, triple[0]));
        row.appendChild(el("td", triple[2] === "text" ? null : "num", triple[1]));
        body.appendChild(row);
      });
      table.appendChild(body);
      box.appendChild(table);

      var notes = $("annual-notes");
      clear(notes);
      a.notes.forEach(function (note) {
        var row = el("div", "finding warning");
        row.appendChild(el("div", "t", "Before this is filed"));
        row.appendChild(el("div", "d", note));
        notes.appendChild(row);
      });

      return api("GET", "/api/document?kind=annual" + yearPart);
    }).then(function (text) {
      $("a-text").textContent = text;
    }).catch(fail);
  }

  /* ---------- workshops ---------- */

  function drawAwareness() {
    if (!state) { return; }
    var body = $("awareness-table").querySelector("tbody");
    clear(body);
    state.awareness.forEach(function (a) {
      var row = document.createElement("tr");
      row.appendChild(el("td", null, a.on));
      row.appendChild(el("td", null, a.kind));
      row.appendChild(el("td", "num", a.participants));
      row.appendChild(el("td", null, a.notes || "—"));
      var actions = document.createElement("td");
      var remove = el("button", null, "Delete");
      remove.type = "button";
      remove.addEventListener("click", function () {
        api("DELETE", "/api/awareness?on=" + encodeURIComponent(a.on) + "&kind=" + encodeURIComponent(a.kind))
          .then(applyState).then(function () { flash("Removed.", "ok"); }).catch(fail);
      });
      actions.appendChild(remove);
      row.appendChild(actions);
      body.appendChild(row);
    });
    $("awareness-empty").hidden = state.awareness.length > 0;
    $("awareness-table").hidden = state.awareness.length === 0;
  }

  /* ---------- parameters ---------- */

  var paramFields = [
    ["minWorkersForIC", "minWorkersForIC"], ["minEmployeeMembers", "minEmployeeMembers"],
    ["minExternalMembers", "minExternalMembers"], ["womenShareNumerator", "womenShare"],
    ["womenShareDenominator", "womenShare"], ["maxTermYears", "maxTermYears"],
    ["inquiryQuorum", "inquiryQuorum"], ["complaintLimitMonths", "complaintLimitMonths"],
    ["complaintExtensionMonths", "complaintExtensionMonths"],
    ["copyToRespondentWorkingDays", "copyToRespondentWorkingDays"],
    ["replyWorkingDays", "replyWorkingDays"], ["inquiryDays", "inquiryDays"],
    ["reportDays", "reportDays"], ["employerActionDays", "employerActionDays"],
    ["appealDays", "appealDays"], ["interimLeaveMonths", "interimLeaveMonths"],
    ["annualDueDay", "annualDue"], ["annualDueMonth", "annualDue"],
    ["termWarnDays", "termWarnDays"], ["clockWarnDays", "clockWarnDays"]
  ];

  var fieldLabels = {
    womenShareNumerator: "Women Members — numerator of the share",
    womenShareDenominator: "Women Members — denominator of the share",
    annualDueDay: "Annual report due — day of the month",
    annualDueMonth: "Annual report due — month"
  };

  function drawParams() {
    var box = $("params-fields");
    clear(box);
    var citations = {};
    state.citations.forEach(function (c) { citations[c.field] = c; });

    paramFields.forEach(function (pair) {
      var field = pair[0];
      var citation = citations[pair[1]] || { label: field, provision: "", confidence: "practice", unit: "" };
      var row = el("div", "param");
      var label = el("div", "l", fieldLabels[field] || citation.label);
      var mark = el("span", "cc" + (citation.confidence === "practice" ? " practice" : ""), "check current rules");
      label.appendChild(mark);
      label.appendChild(el("span", "prov", citation.provision + (citation.unit ? " · " + citation.unit : "")));
      row.appendChild(label);
      var input = document.createElement("input");
      input.type = "number";
      input.min = "0";
      input.step = "1";
      input.id = "p-" + field;
      input.setAttribute("aria-label", fieldLabels[field] || citation.label);
      input.value = state.params[field];
      row.appendChild(input);
      box.appendChild(row);
    });

    var names = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"];
    var week = $("weekly-off");
    clear(week);
    names.forEach(function (name, index) {
      var button = el("button", null, name);
      button.type = "button";
      button.setAttribute("aria-pressed", state.params.weeklyOff.indexOf(index) >= 0 ? "true" : "false");
      button.addEventListener("click", function () {
        button.setAttribute("aria-pressed", button.getAttribute("aria-pressed") === "true" ? "false" : "true");
      });
      week.appendChild(button);
    });
    $("holiday-list").textContent = state.params.holidays.length ? state.params.holidays.join(", ") : "none";
  }

  function collectParams() {
    var out = { weeklyOff: [], holidays: state.params.holidays.slice() };
    paramFields.forEach(function (pair) { out[pair[0]] = num($("p-" + pair[0])); });
    Array.prototype.forEach.call($("weekly-off").querySelectorAll("button"), function (button, index) {
      if (button.getAttribute("aria-pressed") === "true") { out.weeklyOff.push(index); }
    });
    var holiday = $("p-holiday").value;
    if (holiday && out.holidays.indexOf(holiday) === -1) { out.holidays.push(holiday); }
    return out;
  }

  function saveParams() {
    api("PUT", "/api/params", collectParams()).then(applyState).then(function () {
      $("p-holiday").value = "";
      flash("Saved. Every deadline on the register has been recounted.", "ok");
    }).catch(fail);
  }

  function saveWorkplace() {
    api("PUT", "/api/workplace", {
      name: $("s-name").value,
      unit: $("s-unit").value,
      address: $("s-address").value,
      workers: num($("workers")),
      district: $("s-district").value,
      districtOfficer: $("s-do").value,
      signatory: $("s-signatory").value,
      signatoryPost: $("s-post").value,
      policyAdoptedOn: $("s-policy-on").value,
      icOrderRef: $("s-order-ref").value,
      icOrderOn: $("s-order-on").value,
      sheBoxOn: $("s-shebox-on").value,
      sheBoxRef: $("s-shebox-ref").value
    }).then(applyState).then(function () { flash("Saved.", "ok"); }).catch(fail);
  }

  /* ---------- wiring ---------- */

  Array.prototype.forEach.call(document.querySelectorAll(".tabs button"), function (button) {
    button.addEventListener("click", function () { showTab(button.getAttribute("data-tab")); });
  });
  Array.prototype.forEach.call(document.querySelectorAll(".docpick button"), function (button) {
    button.addEventListener("click", function () {
      currentDoc = button.getAttribute("data-doc");
      Array.prototype.forEach.call(document.querySelectorAll(".docpick button"), function (other) {
        other.setAttribute("aria-pressed", other === button ? "true" : "false");
      });
      loadDocument();
    });
  });

  $("asof").addEventListener("change", refreshViews);
  $("workers").addEventListener("change", saveWorkplace);
  $("a-year").addEventListener("change", loadAnnual);
  $("m-save").addEventListener("click", saveMember);
  $("m-clear").addEventListener("click", function () {
    ["m-name", "m-designation", "m-organisation", "m-email", "m-phone", "m-nominated", "m-term"]
      .forEach(function (id) { $(id).value = ""; });
    flash("", null);
  });
  $("c-save").addEventListener("click", saveCase);
  $("c-clear").addEventListener("click", clearCase);
  $("c-delete").addEventListener("click", function () {
    var ref = $("c-ref").value;
    if (!ref) { flash("Put the reference of the case to delete in the form first.", "bad"); return; }
    api("DELETE", "/api/case?ref=" + encodeURIComponent(ref)).then(applyState).then(function () {
      clearCase();
      flash("Deleted " + ref + ". The Committee's own file is still the record.", "ok");
    }).catch(fail);
  });
  $("w-save").addEventListener("click", function () {
    api("PUT", "/api/awareness", {
      on: $("w-on").value, kind: $("w-kind").value,
      participants: num($("w-participants")), notes: $("w-notes").value
    }).then(applyState).then(function () {
      ["w-kind", "w-notes"].forEach(function (id) { $(id).value = ""; });
      flash("Recorded.", "ok");
    }).catch(fail);
  });
  $("s-save").addEventListener("click", saveWorkplace);
  $("p-save").addEventListener("click", saveParams);
  $("p-reset").addEventListener("click", function () {
    api("PUT", "/api/params", state.defaults).then(applyState).then(function () {
      flash("Back to the Act's own figures. Check them against the current text of the Act and the Rules.", "ok");
    }).catch(fail);
  });

  loadState();
})();
