"use strict";
(() => {
  const $ = (id) => document.getElementById(id);
  const templates = JSON.parse($("scan").dataset.scripts);
  const csrf = $("scan").dataset.csrf;
  let machine = "",
    script = "",
    filename = "",
    session = null,
    interval,
    downloaded = false;
  const choices = all("#choices button");
  const win = () => $("os").value === "Windows";
  const mac = () => $("os").value === "macOS";
  const direct = () => $("direct").checked;
  function error(text) {
    $("scanError").textContent = text;
  }
  function add(parent, tag, text, cls = "") {
    const el = document.createElement(tag);
    el.textContent = text;
    el.className = cls;
    parent.append(el);
    return el;
  }
  const distros = {
    Debian: "dpkg-query",
    Ubuntu: "dpkg-query",
    "Linux Mint": "dpkg-query",
    "Raspberry Pi OS": "dpkg-query",
    Fedora: "rpm",
    "Red Hat Enterprise Linux": "rpm",
    "Rocky Linux": "rpm",
    AlmaLinux: "rpm",
    "CentOS Stream": "rpm",
    openSUSE: "rpm",
    "Arch Linux": "pacman",
    "Alpine Linux": "apk",
    "Other / unsure": "",
  };
  for (const label in distros) add($("distro"), "option", label);
  function selectMachine(name) {
    machine = name.trim();
    $("machineName").textContent = machine || "Choose a machine";
    render();
  }
  $("newMachine").onclick = () => {
    $("namer").returnValue = "";
    $("newName").value = "";
    $("namer").showModal();
    $("newName").focus();
  };
  $("namer").onclose = () => {
    if ($("namer").returnValue === "ok") selectMachine($("newName").value);
  };
  $("findMachine").oninput = () => {
    for (const btn of choices)
      btn.hidden = !btn.textContent
        .toLowerCase()
        .includes($("findMachine").value.toLowerCase());
    $("none").hidden = choices.some((b) => !b.hidden);
  };
  $("findMachine").onkeydown = (e) => {
    if (e.key === "Enter") choices.find((b) => !b.hidden)?.click();
  };
  $("machineName").onclick = () => {
    if (!choices.length) return $("newMachine").click();
    $("findMachine").value = "";
    $("findMachine").oninput();
    $("picker").showModal();
  };
  for (const btn of choices)
    btn.onclick = () => {
      $("picker").close();
      selectMachine(btn.textContent);
    };

  const scheme = $("scan").dataset.scheme;
  const available =
    scheme &&
    location.protocol === scheme + ":" &&
    /^[a-z0-9.:\[\]-]+$/i.test(location.host);
  $("direct").disabled = !available;
  $("host").textContent = available
    ? location.origin
    : "Open AcornKeep on your local network or over HTTPS.";
  $("allowHTTP").checked = false;
  const ids = ["jobs", "cron", "linked", "local"];
  function render() {
    error("");
    const os = $("os").value,
      distro = $("distro").value,
      alpine = distro === "Alpine Linux";
    $("distribution").hidden = os !== "Linux";
    $("linked").disabled = !$("jobs").checked && !$("cron").checked;
    const labels = [
      win()
        ? ["Scheduled tasks", "Excludes Microsoft task folders"]
        : mac()
          ? ["Launch agents and daemons", "User and system launchd folders"]
          : [
              alpine
                ? "OpenRC services"
                : distros[distro]
                  ? "Systemd services and timers"
                  : "Service definitions",
              alpine ? "/etc/init.d" : "Includes user units and overrides",
            ],
      win()
        ? ["Startup scripts", "PowerShell and batch files in Startup folders"]
        : [
            "Cron jobs",
            mac()
              ? "User crontab and /etc/crontab"
              : "System schedules and your crontab",
          ],
      ["Scripts called by these jobs", "Review recognized paths separately"],
      [
        "Other local scripts",
        win()
          ? "Scripts in Documents\\Scripts"
          : mac()
            ? "~/bin and /usr/local/bin"
            : "/usr/local/bin and /usr/local/sbin",
      ],
    ];
    ids.forEach((id, i) => {
      let el = $(id).nextElementSibling;
      el.textContent = labels[i][0];
      add(el, "small", labels[i][1]);
    });
    const enabled = ids.filter((id) => $(id).checked && !$(id).disabled);
    const shell = mac() ? "zsh" : alpine || !distros[distro] ? "sh" : "bash";
    const ext = win() ? ".ps1" : mac() ? ".zsh" : ".sh";
    filename = "acornkeep-scan" + ext;
    $("filename").textContent = filename;
    $("downloadScript").textContent = "Download " + ext;
    $("run").textContent = win() ? ".\\" + filename : shell + " " + filename;
    const ready = Boolean(machine && enabled.length && machine.length <= 255);
    const linked = direct() && !session;
    const unencrypted = direct() && scheme === "http";
    $("httpWarning").hidden = !unencrypted;
    if (!unencrypted) $("allowHTTP").checked = false;
    $("next").disabled =
      !ready ||
      (direct() && !available) ||
      (unencrypted && !$("allowHTTP").checked);
    $("next").textContent = linked
      ? "Create link"
      : direct()
        ? "Wait for results"
        : "How to run";
    $("requires").textContent = !machine
      ? "Choose or name a machine."
      : machine.length > 255
        ? "Use a shorter machine name."
        : !enabled.length
          ? "Choose at least one source."
          : win()
            ? "Requires Windows PowerShell 5.1 or later."
            : "Requires Python 3.8 or later on the machine.";
    $("privacy").textContent = direct()
      ? linked
        ? "Create a private link to enable copying and downloading."
        : "Keep this tab open and the script private. The key works once for 30 minutes. You confirm before sending."
      : "The script asks before saving scan.json. Keep it private. Files may contain passwords.";
    const vars = {
      NAME: win()
        ? Array.from(new TextEncoder().encode(machine)).join(",")
        : JSON.stringify(machine).slice(1, -1),
      OS: os,
      TARGET: mac() ? os : distro,
      PACKAGE: distros[distro],
      INIT: alpine ? "openrc" : distros[distro] ? "systemd" : "auto",
      HOST: location.host,
      SCHEME: scheme,
      CONNECTION: scheme === "http" ? "HTTPConnection" : "HTTPSConnection",
      WARNING: unencrypted
        ? "HTTP is unencrypted. Anyone intercepting this transfer can read or change the files. "
        : "",
      KEY: session?.key || "CREATE_LINK_FIRST",
      SOURCES: win()
        ? enabled.map((s) => "'" + s + "'").join(", ")
        : JSON.stringify(enabled),
    };
    const suffix = win() ? ".ps1" : ".py";
    const body = (
      templates[win() ? "windows.ps1" : "unix.py"] +
      "\n" +
      templates[(direct() ? "send" : "save") + suffix]
    ).replace(/@([A-Z]+)@/g, (_, key) => vars[key]);
    const head = shell === "bash" ? "#!/usr/bin/env bash" : "#!/bin/" + shell;
    script = win()
      ? body
      : head +
        "\ncommand -v python3 >/dev/null || { echo 'Install Python 3 first.'; exit 1; }\npython3 -I - 3<&0 <<'ACORNKEEP_PY'\n" +
        body +
        "ACORNKEEP_PY\n";
    if (!enabled.length) script = "# Choose at least one source.\n";
    $("code").replaceChildren();
    $("jump").replaceChildren();
    script
      .trimEnd()
      .split("\n")
      .forEach((line, i) => {
        const node = add(
          $("code"),
          "span",
          line + "\n",
          /^\s*#/.test(line)
            ? "comment"
            : /^\s*(def|class|if|function|try|import|from|return|\$)/.test(line)
              ? "keyword"
              : "",
        );
        node.dataset.line = i + 1;
        if (!i || /^# (Scan sources|File checks|Results)$/.test(line))
          add($("jump"), "option", i ? line.slice(2) : "Start").value = i;
      });
    $("code").scrollTop = 0;
    one("#editor .copy").dataset.copy = JSON.stringify(script);
    one("#editor .copy").disabled = $("downloadScript").disabled =
      !ready || linked;
  }
  $("settings").onchange = (e) => {
    if (!e.target.closest("dialog")) {
      downloaded = false;
      render();
      if (e.target === $("direct") && !$("httpWarning").hidden)
        $("httpWarning").scrollIntoView({ block: "nearest" });
    }
  };
  $("jump").onchange = () => {
    const pre = $("code");
    pre.scrollTop +=
      pre.children[+$("jump").value].getBoundingClientRect().top -
      pre.getBoundingClientRect().top -
      12;
    pre.focus({ preventScroll: true });
  };
  $("expand").onclick = $("again").onclick = () => {
    $("full").append($("editor"));
    $("full").showModal();
  };
  $("full").onclose = () => $("privacy").before($("editor"));
  function download(text, name) {
    const a = document.createElement("a");
    a.href = URL.createObjectURL(new Blob([text], { type: "text/plain" }));
    a.download = name;
    a.click();
    setTimeout(() => URL.revokeObjectURL(a.href), 5000);
  }
  $("downloadScript").onclick = () => {
    download(script, filename);
    downloaded = true;
  };
  one("#editor .copy").addEventListener("click", () => (downloaded = false));
  async function api(action, id = "") {
    const response = await fetch("/scan/" + action, {
      method: "POST",
      body: new URLSearchParams({
        csrf,
        id,
        allowHTTP: action === "start" && $("allowHTTP").checked ? "yes" : "no",
      }),
    });
    if (!response.ok)
      throw Error(
        response.status === 410
          ? "The link expired or was canceled. Create a new one."
          : response.status === 429
            ? "Too many active scans. Cancel one or wait for it to expire."
            : "Check your connection and sign in again.",
      );
    return response.status === 204 ? null : response.json();
  }
  function screen(id) {
    for (const part of ["setup", "waiting", "results"])
      $(part).hidden = id !== part;
    window.scrollTo(0, 0);
  }
  function clear() {
    clearInterval(interval);
    const old = session;
    session = null;
    $("allowHTTP").checked = false;
    if (old)
      api("cancel", old.id).catch(() =>
        error(
          "Could not confirm cancellation. The key expires automatically after 30 minutes.",
        ),
      );
    $("settings").inert = false;
    $("items").replaceChildren();
    $("openFile").disabled = false;
    $("cancelLink").hidden = true;
    screen("setup");
    error("");
    render();
  }
  $("cancelScan").onclick = $("done").onclick = $("cancelLink").onclick = clear;
  async function poll(job) {
    if (job !== session) return;
    const remaining = Math.ceil((job.until - Date.now()) / 1000);
    if (remaining <= 0) {
      clear();
      error("The link expired. Create a new one.");
      return;
    }
    const time =
      Math.floor(remaining / 60) +
      ":" +
      String(remaining % 60).padStart(2, "0");
    $("clock").textContent = "Link expires in " + time;
    $("cancelLink").textContent = "Cancel link (" + time + ")";
    if (job.polling) return;
    job.polling = true;
    try {
      const report = await api("poll", job.id);
      if (job === session && report) review(report, machine);
    } catch (e) {
      if (job === session) {
        if (e.message.includes("expired")) clear();
        error(e.message);
      }
    } finally {
      job.polling = false;
    }
  }
  $("next").onclick = async () => {
    error("");
    if (direct() && !session) {
      $("next").disabled = true;
      $("settings").inert = true;
      $("openFile").disabled = true;
      try {
        session = await api("start");
        session.until = Date.now() + 1800000;
        $("cancelLink").hidden = false;
        const job = session;
        interval = setInterval(() => poll(job), 2500);
        render();
        poll(job);
      } catch (e) {
        clear();
        error(e.message);
      }
      return;
    }
    screen("waiting");
    $("stateTitle").textContent = direct()
      ? "Waiting for results"
      : "Save results locally";
    $("stateTitle").focus();
    $("clock").hidden = !direct();
    $("machineTitle").textContent = "On " + machine;
    const editor = win()
      ? "Notepad"
      : $("run").textContent.startsWith("sh ")
        ? "a text editor"
        : "nano";
    $("instructions").textContent =
      (downloaded
        ? "Copy " + filename + " to a private folder."
        : "Paste the script into " +
          editor +
          " and save it as " +
          filename +
          " in a private folder.") +
      " Open " +
      (win() ? "PowerShell" : "a terminal") +
      " there and run this command as your usual user.";
    $("resultTitle").textContent = direct()
      ? "Confirm the destination"
      : "Open the report";
    $("resultHelp").textContent = direct()
      ? (scheme === "http" ? "HTTP is unencrypted. " : "") +
        "Check that the script asks to send to " +
        location.origin +
        ". This page opens your report automatically."
      : "Save scan.json and bring it to this device to review the files.";
    $("loadFile").hidden = direct();
  };
  $("openFile").onclick = $("loadFile").onclick = () => $("reportFile").click();
  $("reportFile").onchange = async () => {
    const file = $("reportFile").files[0];
    $("reportFile").value = "";
    if (!file) return;
    try {
      if (file.size > 8388608) throw Error("Choose a report up to 8 MiB.");
      const data = new TextDecoder("utf-8", { fatal: true }).decode(
        await file.arrayBuffer(),
      );
      if (!session) review(JSON.parse(data));
    } catch {
      error(
        "Check the file references and format. Choose an AcornKeep v1 report up to 8 MiB.",
      );
    }
  };
  function review(report, name) {
    const { files, machine: source } = report;
    const str = (s) => typeof s === "string" && s.trim() !== "";
    if (
      report.format !== "acornkeep.scan" ||
      report.version !== 1 ||
      !["Windows", "macOS", "Linux"].includes(source?.platform) ||
      !str(source.hostname) ||
      !Array.isArray(files) ||
      !files.length ||
      files.length > 1000 ||
      new Set(files.map((f) => f.id)).size !== files.length ||
      files.some(
        (f) =>
          !str(f.id) ||
          !str(f.path) ||
          typeof f.contents !== "string" ||
          f.contents.includes("\0") ||
          new Blob([f.contents]).size > 1048576,
      )
    )
      throw Error("Invalid report.");
    const byID = new Map(files.map((f) => [f.id, f]));
    const uses = new Map();
    const filenameOf = (f) => f.path.split(/[\\/]/).pop() || f.path;
    let groups = report.suggestions;
    // Older generated reports omitted suggestion metadata.
    if (groups === undefined || (Array.isArray(groups) && !groups.length)) {
      groups = files.map((f) => ({
        title: filenameOf(f),
        type: "Config change",
        files: [f.id],
      }));
    }
    const kinds = [
      "General",
      "Script",
      "Service",
      "Scheduled job",
      "Config change",
    ];
    if (
      !Array.isArray(groups) ||
      groups.length > 1000 ||
      new Set(files.map((f) => f.path)).size !== files.length
    )
      throw Error("Invalid scan groups.");
    for (const g of groups) {
      if (
        !str(g?.title) ||
        !kinds.includes(g.type) ||
        !Array.isArray(g.files) ||
        !g.files.length ||
        g.files.length > 100 ||
        new Set(g.files).size !== g.files.length
      )
        throw Error("Invalid scan group.");
      for (const id of g.files) {
        if (!byID.has(id)) throw Error("Missing file in scan group.");
        uses.set(id, (uses.get(id) || 0) + 1);
      }
    }
    if (uses.size !== files.length) throw Error("Unassigned scan file.");
    if ($("full").open) $("full").close();
    clear();
    screen("results");
    $("server").value = name || source.hostname;
    const count = (n) => n + (n === 1 ? " file" : " files");
    $("summary").textContent =
      source.platform +
      " · " +
      count(files.length) +
      " · " +
      groups.length +
      (groups.length === 1 ? " suggestion" : " suggestions");
    for (const group of groups) {
      const row = add($("items"), "details", "", "suggestion");
      row.name = "suggestions";
      const summary = add(row, "summary", "");
      const heading = add(summary, "strong", group.title);
      add(summary, "small", group.type + " · " + count(group.files.length));
      const label = add(row, "label", "Entry title");
      const title = add(label, "input", "");
      title.value = group.title;
      title.oninput = () =>
        (heading.textContent = title.value.trim() || group.title);
      const body = add(row, "div", "");
      const members = group.files.map((id) => byID.get(id));
      // Render shared file contents only while their suggestion is open.
      row.ontoggle = () => {
        body.replaceChildren();
        if (!row.open) return;
        for (const f of members) {
          const line = add(body, "div", f.path, "scan-path");
          const notes = [];
          if (uses.get(f.id) > 1)
            notes.push(
              "Shared by " +
                uses.get(f.id) +
                " suggestions. Each saved entry gets a copy.",
            );
          if (f.package === "unknown") notes.push("Package ownership unknown");
          if (notes.length) add(line, "small", notes.join(" · "));
          add(body, "pre", f.contents);
        }
      };
      const btn = add(row, "button", "Save as new entry", "primary");
      const status = add(row, "p", "");
      status.setAttribute("role", "status");
      btn.onclick = async () => {
        if (!title.value.trim() || !$("server").value.trim()) {
          status.textContent = "Enter a title and machine name.";
          return;
        }
        btn.disabled = true;
        const entry = {
          Title: title.value,
          Server: $("server").value,
          Platforms: [source.platform],
          Type: group.type,
          Files: members.map((f) => ({
            Name: filenameOf(f),
            Path: f.path,
            Contents: f.contents,
            Owner: typeof f.owner === "string" ? f.owner : "",
            Mode: typeof f.mode === "string" ? f.mode : "",
          })),
        };
        try {
          const r = await fetch("/save", {
            method: "POST",
            headers: {
              "Content-Type": "application/json",
              "X-CSRF-Token": csrf,
            },
            body: JSON.stringify(entry),
          });
          if (!r.ok) throw Error();
          btn.remove();
          title.disabled = true;
          add(summary, "small", "Saved");
          status.textContent = "Saved. ";
          add(status, "a", "Open entry").href =
            "/entry?id=" + Number(await r.text());
        } catch {
          status.textContent =
            "Could not save this entry. Check the size, connection and sign-in.";
          btn.disabled = false;
        }
      };
    }
    if (Array.isArray(report.issues) && report.issues.length) {
      const details = add($("items"), "details", "");
      add(details, "summary", "Scan notices (" + report.issues.length + ")");
      for (const issue of report.issues.slice(0, 5000))
        if (typeof issue?.path === "string" && typeof issue.reason === "string")
          add(details, "p", issue.path + " · " + issue.reason);
    }
    one("#results h1").focus();
  }
  selectMachine(choices[0]?.textContent || "");
})();
