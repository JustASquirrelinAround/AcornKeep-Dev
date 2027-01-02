"use strict";
globalThis.mountScan = (pane) => {
  const one = (selector) => pane.querySelector(selector);
  const $ = (id) => one("#" + id);
  const templates = JSON.parse($("scan").dataset.scripts);
  const csrf = $("scan").dataset.csrf;
  let machine = "",
    script = "",
    filename = "",
    session = null,
    interval,
    downloaded = false;
  let choices = [...pane.querySelectorAll("#choices button")];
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
  let reviewing = null;
  function selectMachine(name) {
    if (reviewing) return reviewing.choose(name);
    machine = name.trim();
    $("machineName").textContent = machine || "Choose a machine";
    render();
  }
  $("newMachine").onclick = () => {
    $("namer").returnValue = "";
    $("newName").value = "";
    $("newName").setCustomValidity("");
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
    if (e.key !== "Enter") return;
    // Closing the dialog restores focus to the trigger. Do not activate it again.
    e.preventDefault();
    choices.find((b) => !b.hidden)?.click();
  };
  $("machineName").onclick = () => {
    if (!choices.length) return $("newMachine").click();
    $("findMachine").value = "";
    $("findMachine").oninput();
    $("picker").showModal();
  };
  function bindChoices() {
    for (const btn of choices)
      btn.onclick = () => {
        $("picker").close();
        selectMachine(btn.textContent);
      };
  }
  bindChoices();
  const scheme = $("scan").dataset.scheme;
  const available =
    scheme &&
    location.protocol === scheme + ":" &&
    /^[a-z0-9.:\[\]-]+$/i.test(location.host);
  $("direct").disabled = !available;
  $("host").textContent = available
    ? location.origin
    : "Open AcornKeep on your local network or over HTTPS.";
  const ids = ["jobs", "cron", "linked", "local"];
  function preview(guide) {
    $("sourceView").setAttribute("aria-pressed", String(!guide));
    $("guideView").setAttribute("aria-pressed", String(guide));
    $("guide").hidden = !guide;
    $("code").hidden = $("jump").hidden = $("wrapLabel").hidden = guide;
  }
  $("sourceView").onclick = () => preview(false);
  $("guideView").onclick = () => preview(true);
  $("wrap").onchange = () =>
    $("code").classList.toggle("nowrap", !$("wrap").checked);

  function explainScript(enabled, labels, platform) {
    const guide = $("guide");
    guide.replaceChildren();
    guide.scrollTop = 0;
    if (!enabled.length) {
      add(guide, "p", "Choose what to include to see how the script works.");
      return;
    }
    add(guide, "h3", "What it reads on " + platform);
    const list = add(guide, "ul", "");
    for (const id of enabled) {
      const [name, where] = labels[ids.indexOf(id)];
      const why = {
        jobs: "See what runs automatically and how it starts.",
        cron: win()
          ? "See what runs when someone signs in."
          : "See when each command runs.",
        linked: "Keep the instructions a job uses with the job itself.",
        local: "Find tools you may also run by hand.",
      };
      const item = add(list, "li", "");
      add(item, "strong", name + ". ");
      item.append(why[id] + " ");
      add(item, "small", where);
    }
    add(guide, "h3", "What goes in the report");
    add(
      guide,
      "p",
      ($("manual").checked
        ? "You choose files by number in the terminal."
        : "The script includes matching files it can read.") +
        " It records the computer name, file paths and contents so you can recreate the setup. These files may contain passwords or tokens. The script never runs the files it finds.",
    );
    add(
      guide,
      "h3",
      direct() ? "Sending to AcornKeep" : "Saving on the machine",
    );
    add(
      guide,
      "p",
      direct()
        ? "Check the list and destination. Type view to read the report, y to send it to " +
            location.origin +
            " or press Enter to cancel. " +
            (scheme === "http" ? "HTTP is unencrypted. " : "") +
            "The link works once for 30 minutes."
        : "The script writes scan.json in the current folder without replacing an existing file. Nothing is uploaded. Open scan.json in AcornKeep to choose which entries to save.",
    );
  }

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
      ["Scripts called by these jobs", "Include recognized script paths"],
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
    explainScript(
      enabled,
      labels,
      os === "Linux" ? os + " (" + distro + ")" : os,
    );
    const shell = mac() ? "zsh" : alpine || !distros[distro] ? "sh" : "bash";
    const ext = win() ? ".ps1" : mac() ? ".zsh" : ".sh";
    filename = "acornkeep-scan" + ext;
    $("filename").textContent = filename;
    $("downloadScript").textContent = "Download " + ext;
    $("run").textContent = win() ? ".\\" + filename : shell + " " + filename;
    numberLines($("run"));
    const ready = Boolean(machine && enabled.length && machine.length <= 255);
    const linked = direct() && !session;
    const unencrypted = direct() && scheme === "http";
    $("httpWarning").hidden = !unencrypted;

    $("next").disabled = !ready || (direct() && !available);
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
      : "The script saves scan.json in the current folder. Keep it private.";
    const vars = {
      MANUAL: win()
        ? "$" + $("manual").checked
        : $("manual").checked
          ? "True"
          : "False",
      DIRECT: win() ? "$" + direct() : direct() ? "True" : "False",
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
      WARNING: unencrypted ? "HTTP is unencrypted. " : "",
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
    one("#scriptEditor .copy").dataset.copy = JSON.stringify(script);
    one("#scriptEditor .copy").disabled = $("downloadScript").disabled =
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
    $("full").append($("scriptEditor"));
    $("full").showModal();
  };
  $("full").onclose = () => $("privacy").before($("scriptEditor"));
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
  one("#scriptEditor .copy").addEventListener(
    "click",
    () => (downloaded = false),
  );
  async function api(action, id = "") {
    const response = await fetch("/scan/" + action, {
      method: "POST",
      body: new URLSearchParams({
        csrf,
        id,
        allowHTTP:
          action === "start" && direct() && scheme === "http" ? "yes" : "no",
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
    for (const part of ["setup", "waiting", "results", "success"])
      $(part).hidden = id !== part;
    if (pane.isConnected) window.scrollTo(0, 0);
    else pane.savedScroll = 0;
  }
  function clear() {
    clearInterval(interval);
    const old = session;
    session = null;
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
      if (job === session && report) await review(report, machine);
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
    $("selectionHelp").textContent = $("manual").checked
      ? "Enter file numbers separated by spaces. Press Enter to skip a list."
      : "The script includes files from the sources you chose.";
    $("resultTitle").textContent = direct()
      ? "Confirm the destination"
      : "Open the report";
    $("resultHelp").textContent = direct()
      ? "Check the file list and destination (" +
        location.origin +
        "). Type y to send or view to inspect the report first."
      : "The script saves scan.json in the current folder. Open it here to review the files.";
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
      if (!session) await review(parseReport(data));
    } catch {
      error(
        "Check the file references and format. Choose an AcornKeep v1 report up to 8 MiB.",
      );
    }
  };
  async function review(report, name) {
    const { files, machine: source } = report;
    const str = (s) => typeof s === "string" && s.trim() !== "";
    const only = (obj, keys) =>
      Object.keys(obj).every((key) => keys.includes(key));
    if (
      report.scanned_at !== undefined &&
      (!/^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ$/.test(report.scanned_at) ||
        new Date(report.scanned_at).toISOString() !==
          report.scanned_at.replace("Z", ".000Z"))
    )
      throw Error("Invalid scan time.");
    if (
      !only(report, [
        "format",
        "version",
        "scanned_at",
        "machine",
        "files",
        "suggestions",
        "issues",
      ]) ||
      !only(source, ["hostname", "platform", "os"]) ||
      (source.os !== undefined && !str(source.os)) ||
      report.format !== "acornkeep.scan" ||
      report.version !== 1 ||
      !["Windows", "macOS", "Linux"].includes(source?.platform) ||
      !str(source.hostname) ||
      !Array.isArray(files) ||
      (!files.length && !report.issues?.length) ||
      files.length > 1000 ||
      new Set(files.map((f) => f.id)).size !== files.length ||
      files.some(
        (f) =>
          !only(f, ["id", "path", "contents", "package", "owner", "mode"]) ||
          (f.owner !== undefined && !str(f.owner)) ||
          (f.mode !== undefined &&
            (!str(f.mode) || !/^[0-7]{4}$/.test(f.mode))) ||
          ![undefined, "unknown", "unowned"].includes(f.package) ||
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
        !only(g, ["title", "files", "type"]) ||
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
    const issues = report.issues ?? [];
    if (
      !Array.isArray(issues) ||
      issues.length > 5000 ||
      issues.some(
        (i) =>
          !only(i, ["path", "reason", "files"]) ||
          !str(i.path) ||
          !str(i.reason) ||
          (i.files !== undefined &&
            (!Array.isArray(i.files) || i.files.some((id) => !byID.has(id)))),
      )
    )
      throw Error("Invalid notices.");
    let info;
    try {
      info = await api("review");
    } catch (e) {
      error(e.message);
      return;
    }
    if (reviewing || (name && !session)) {
      api("discard", info.Ticket).catch(() => {});
      return;
    }
    if ($("full").open) $("full").close();
    clear();
    screen("results");
    if (!pane.isConnected)
      document.getElementById("scanReady").textContent = "Scan results ready";
    const { Machines: machines, Ticket } = info;
    const normalize = (s) => s.trim().replace(/\s+/g, " ").toLowerCase();
    const matches = machines.filter((m) =>
      [m.Name, m.Hostname].some(
        (n) => normalize(n) === normalize(source.hostname),
      ),
    );
    const count = (n) => n + (n === 1 ? " file" : " files");
    $("summary").textContent =
      "Scanned from " +
      source.hostname +
      " · " +
      source.platform +
      " · " +
      count(files.length) +
      ". Check the files before importing. Automatic checks can miss secrets.";
    const notice = $("notices");
    notice.replaceChildren();
    notice.hidden = !issues.length;
    notice.open = !groups.length;
    const explanations = {
      unreadable: "Could not read this source",
      unclear: "Could not identify the script",
      too_large: "Larger than 1 MiB",
      limit: "Scan limit reached",
      link: "Skipped a symbolic link",
      binary: "Unsupported file format",
      packaged: "Installed by a package",
    };
    const explain = (i) =>
      i.path +
      " · " +
      (Object.hasOwn(explanations, i.reason)
        ? explanations[i.reason]
        : i.reason);
    add(notice, "summary", "Scan notices (" + issues.length + ")");
    const noticesByFile = new Map();
    for (const i of issues.sort(
      (a, b) =>
        Number(a.reason === "packaged") - Number(b.reason === "packaged"),
    )) {
      add(notice, "p", explain(i));
      if (i.reason !== "packaged")
        for (const id of i.files || []) {
          if (!noticesByFile.has(id)) noticesByFile.set(id, []);
          noticesByFile.get(id).push(i);
        }
    }
    let dest,
      ready = false,
      paths = new Map(),
      active,
      busy = false;
    const flags = new Map(files.map((f) => [f.id, warningParts(f.contents)]));
    const drafts = groups.map((g) => ({
      group: g,
      title: g.title,
      purpose: "",
      members: g.files.map((id) => byID.get(id)),
      issues: new Set(g.files.flatMap((id) => noticesByFile.get(id) || [])),
    }));
    const selected = () => drafts.filter((d) => d.check.checked);
    const inspect = $("inspect");
    const mobile = matchMedia("(max-width:810px)");
    function position() {
      if (active) {
        inspect.hidden = false;
        active.button.setAttribute("aria-expanded", "true");
      }
      if (mobile.matches && active) active.row.after(inspect);
      else one(".review-grid").append(inspect);
    }
    mobile.onchange = position;
    function update() {
      const n = selected().length;
      $("count").textContent = n + " of " + drafts.length + " selected";
      $("selectAll").disabled = !drafts.length;
      $("selectAll").checked = !!n && n === drafts.length;
      $("selectAll").indeterminate = !!n && n < drafts.length;
      $("import").disabled = !ready || !n;
    }
    function warnings(d, box) {
      for (const i of d.issues) add(box, "p", explain(i));
      for (const f of d.members) {
        const flag = flags.get(f.id);
        if (flag.length) {
          const note = add(box, "p", f.path + " · ", "secret-warning");
          linkWarnings(note, flag, (line) => {
            if (busy) return;
            if (dialog.open) dialog.close();
            if (active !== d) open(d);
            const file =
              inspect.querySelectorAll("details")[d.members.indexOf(f)];
            file.open = true;
            jumpToLine(file.querySelector("pre"), line);
          });
        }
        const hits = paths.get(f.path);
        if (!hits) continue;
        const line = add(box, "p", f.path + " already saved in ");
        hits.forEach((hit, i) => {
          if (i) line.append(", ");
          const link = add(
            line,
            "a",
            hit.Title + (hit.Archived ? " (archived)" : ""),
          );
          link.target = "_blank";
          link.rel = "noopener";
          link.href =
            "/entry?id=" + hit.ID + (hit.Archived ? "&archive=1" : "");
        });
      }
    }
    function refresh() {
      for (const d of drafts) {
        const duplicate = d.members.some((f) => paths.has(f.path));
        d.alert.textContent = [
          d.members.some((f) => flags.get(f.id).length)
            ? "Check for secrets"
            : "",
          duplicate ? "Path already saved" : "",
          d.issues.size ? "Skipped files" : "",
        ]
          .filter(Boolean)
          .join(" · ");
      }
      if (active) {
        active.warnings.replaceChildren();
        warnings(active, active.warnings);
      }
      update();
    }
    async function choose(value) {
      const name = value.trim().replace(/\s+/g, " ");
      dest =
        machines.find((m) => normalize(m.Name) === normalize(name)) ||
        (name ? { ID: 0, Name: name } : null);
      $("destination").textContent = dest?.Name || "Choose a machine";
      $("match").textContent = !dest
        ? "More than one machine matches. Choose one."
        : !dest.ID
          ? "New machine. It will be added when you import."
          : matches.includes(dest)
            ? "Matches a machine you already have."
            : "Scanned from " + source.hostname + ".";
      ready = dest?.ID === 0;
      paths.clear();
      refresh();
      if (!dest?.ID) return;
      const target = dest;
      try {
        const saved = await api("paths", dest.ID);
        if (dest !== target || reviewing?.choose !== choose) return;
        for (const f of saved) {
          if (f.Path.startsWith("crontab:") || f.Path === "User crontab")
            continue;
          if (!paths.has(f.Path)) paths.set(f.Path, []);
          paths.get(f.Path).push(f);
        }
        ready = true;
        refresh();
      } catch {
        if (target === dest)
          $("match").textContent =
            "Could not check saved paths. Choose the machine again.";
      }
    }
    function open(d) {
      if (active) {
        active.button.removeAttribute("aria-current");
        active.button.setAttribute("aria-expanded", "false");
      }
      active = d;
      d.button.setAttribute("aria-current", "true");
      inspect.replaceChildren();
      position();
      const label = add(inspect, "label", "Entry title");
      const title = add(label, "input", "");
      title.id = "entryTitle";
      title.value = d.title;
      title.oninput = () => {
        title.setCustomValidity("");
        d.title = title.value;
        d.heading.textContent = d.title.trim() || d.group.title;
        d.check.setAttribute("aria-label", "Select " + d.heading.textContent);
      };
      const purpose = add(
        add(inspect, "label", "Purpose (optional)"),
        "textarea",
        "",
      );
      purpose.rows = 2;
      purpose.value = d.purpose;
      purpose.id = "purpose";
      purpose.oninput = () => (d.purpose = purpose.value);
      d.warnings = add(inspect, "div", "", "warnings");
      warnings(d, d.warnings);
      add(inspect, "h2", count(d.members.length));
      for (const f of d.members) {
        const file = add(inspect, "details", "");
        const summary = add(file, "summary", f.path);
        const notes = [f.owner, f.mode].filter(Boolean);
        if (uses.get(f.id) > 1)
          notes.push(
            "Shared by " +
              uses.get(f.id) +
              " suggestions. Each entry gets a copy.",
          );
        if (f.package === "unknown") notes.push("Package ownership unknown");
        if (f.path.startsWith("crontab:") || f.path === "User crontab")
          notes.push("Original path unknown");
        if (notes.length) add(summary, "small", notes.join(" · "));
        const pre = add(file, "pre", f.contents);
        pre.tabIndex = 0;
        numberLines(pre);
        file.open = f === d.members[0];
      }
      inspect.scrollTop = 0;
    }
    for (const d of drafts) {
      d.row = add($("items"), "div", "", "suggestion");
      d.check = add(d.row, "input", "");
      d.check.type = "checkbox";
      d.check.setAttribute("aria-label", "Select " + d.title);
      d.check.onchange = update;
      d.button = add(d.row, "button", "");
      d.heading = add(d.button, "strong", d.title);
      add(d.button, "small", d.group.type + " · " + count(d.members.length));
      d.alert = add(d.button, "small", "", "warnings");
      d.button.setAttribute("aria-expanded", "false");
      d.button.onclick = () => {
        if (active === d && mobile.matches && !inspect.hidden) {
          d.button.setAttribute("aria-expanded", "false");
          inspect.hidden = true;
          return;
        }
        open(d);
        if (mobile.matches) d.row.scrollIntoView({ block: "start" });
      };
    }
    $("selectAll").onchange = () => {
      for (const d of drafts) d.check.checked = $("selectAll").checked;
      update();
    };
    const setupChoices = choices;
    $("choices").replaceChildren();
    choices = machines.map((m) => add($("choices"), "button", m.Name));
    bindChoices();
    $("destination").onclick = $("machineName").onclick;
    $("createMachine").onclick = $("newMachine").onclick;
    reviewing = { choose };
    $("newName").oninput = () => $("newName").setCustomValidity("");
    $("namer").querySelector("form").onsubmit = (e) => {
      if (
        e.submitter?.value === "ok" &&
        machines.some(
          (m) => normalize(m.Name) === normalize($("newName").value),
        )
      ) {
        e.preventDefault();
        $("newName").setCustomValidity(
          "Choose the existing machine or enter a different name.",
        );
        $("newName").reportValidity();
      }
    };
    inspect.hidden = false;
    if (drafts.length) open(drafts[0]);
    else inspect.textContent = "No entries to import. Check the scan notices.";
    choose(matches.length > 1 ? "" : matches[0]?.Name || source.hostname);
    const initial = dest?.Name;
    const dialog = $("confirmImport");
    const expiry = setTimeout(() => {
      if (!busy) {
        finish();
        error("Review expired. Open the report again.");
      }
    }, 86400000);
    function finish() {
      document.getElementById("scanReady").textContent = "";
      clearTimeout(expiry);
      mobile.onchange = null;
      reviewing = null;
      choices = setupChoices;
      $("choices").replaceChildren(...choices);
      $("namer").querySelector("form").onsubmit = null;
      $("newName").oninput = null;
      $("newName").value = "";
      for (const id of [
        "summary",
        "match",
        "destination",
        "confirmTitle",
        "importError",
      ])
        $(id).textContent = "";
      $("newName").setCustomValidity("");
      for (const id of ["done", "import", "back", "saveBatch"])
        $(id).onclick = null;
      $("selectAll").onchange = null;
      dialog.oncancel = null;
      for (const el of [dialog, $("namer"), $("picker")]) el.close();
      for (const el of [inspect, notice, $("selection")]) el.replaceChildren();
      one(".review-grid").append(inspect);
      clear();
      api("discard", Ticket).catch(() => {});
    }
    $("done").onclick = () => {
      if (
        (dest?.Name !== initial ||
          drafts.some(
            (d) => d.check.checked || d.title !== d.group.title || d.purpose,
          )) &&
        !confirm("Discard your selections and edits?")
      )
        return;
      finish();
    };
    $("import").onclick = () => {
      const invalid = selected().find((d) => !d.title.trim());
      if (invalid) {
        open(invalid);
        $("entryTitle").focus();
        $("entryTitle").setCustomValidity("Enter a title.");
        $("entryTitle").reportValidity();
        return;
      }
      $("confirmTitle").textContent = "Import to " + dest.Name + "?";
      $("selection").replaceChildren();
      for (const d of selected()) {
        add($("selection"), "strong", d.title.trim());
        warnings(d, $("selection"));
      }
      const n = selected().length;
      $("saveBatch").textContent =
        "Import " + n + (n === 1 ? " entry" : " entries");
      $("importError").textContent = "";
      dialog.showModal();
    };
    $("back").onclick = () => dialog.close();
    dialog.oncancel = (e) => {
      if (busy) e.preventDefault();
    };
    $("saveBatch").onclick = async () => {
      const batch = selected();
      const ids = new Set(batch.flatMap((d) => d.group.files));
      const payload = {
        Ticket,
        ID: dest.ID,
        Name: dest.Name,
        Purposes: batch.map((d) => d.purpose),
        Report: {
          format: report.format,
          version: 1,
          machine: source,
          scanned_at: report.scanned_at,
          files: files.filter((f) => ids.has(f.id)),
          suggestions: batch.map((d) => ({
            ...d.group,
            title: d.title.trim(),
          })),
        },
      };
      const target = dest.Name;
      busy = $("saveBatch").disabled = $("back").disabled = true;
      try {
        const response = await fetch("/scan/import", {
          method: "POST",
          headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
          body: JSON.stringify(payload),
        });
        if (!response.ok) {
          $("importError").textContent = [400, 409, 410, 413].includes(
            response.status,
          )
            ? await response.text()
            : "Could not import. Check your connection and sign-in.";
          return;
        }
        const saved = await response.json();
        finish();
        invalidateLists();
        screen("success");
        $("savedCount").textContent =
          saved.length +
          (saved.length === 1 ? " entry imported" : " entries imported");
        $("savedMachine").textContent = target;
        $("savedLinks").replaceChildren();
        saved.forEach(
          (id, i) =>
            (add($("savedLinks"), "a", batch[i].title).href =
              "/entry?id=" + id),
        );
        $("savedCount").focus();
      } catch {
        $("importError").textContent =
          "Could not confirm the import. Check Entries before trying again.";
      } finally {
        busy = $("saveBatch").disabled = $("back").disabled = false;
      }
    };
    if (pane.isConnected) one("#results h1").focus();
  }
  function parseReport(raw) {
    const report = JSON.parse(raw, (_, value) => {
      if (
        typeof value === "string" &&
        (value.includes("\0") || /[\uD800-\uDFFF]/u.test(value))
      )
        throw Error("Invalid text");
      return value;
    });
    // JSON.parse silently keeps the last duplicate. Check keys in each object.
    const stack = [];
    for (const token of raw.matchAll(/"(?:[^"\\]|\\.)*"\s*:?|[{}]/g)) {
      const part = token[0];
      if (part === "{") stack.push(new Set());
      else if (part === "}") stack.pop();
      else if (part.endsWith(":")) {
        const key = JSON.parse(part.slice(0, -1));
        const keys = stack.at(-1);
        if (keys.has(key)) throw Error("Duplicate key");
        keys.add(key);
      }
    }
    return report;
  }
  selectMachine(choices[0]?.textContent || "");
};
