import React, { useRef, useState, useEffect, useLayoutEffect } from "react";
import { Job, PictureChooser, SummaryDevice } from "./art.jsx";
import { flushSync } from "react-dom";
import { createRoot } from "react-dom/client";
import {
  Button,
  Field,
  Stage,
  Steps,
  FileFields,
  Where,
  SecretWarning,
  selectLine,
} from "./controls.jsx";
import {
  content,
  draft,
  details,
  enterAction,
  groups,
  hasText,
  initialStep,
  item,
  payload,
  readFiles,
  reinsert,
  restoreGroup,
  singleLine,
  suggest,
  swap,
  validate,
} from "./model.js";
import { stripPrompts, splitCommands } from "./offers.js";
import { persist } from "./request.js";

const short = (text) => (text?.length > 100 ? text.slice(0, 99) + "…" : text);
const idFor = (key) =>
  typeof key === "number"
    ? "Name-" + key
    : { where: "Server-entry", notes: "Notes-entry", type: "type" }[key];

function Editor({ root, original, duplicate, editing, options }) {
  const [entry, setEntry] = useState(original);
  const [step, setStep] = useState(
    initialStep(original, duplicate, window.akView.phone.matches),
  );
  const [note, setNote] = useState(
    !original.Command && !original.CommandDescription && !!original.Notes,
  );
  const [named, setNamed] = useState(Boolean(original.ID || duplicate));
  const e = named
    ? entry
    : { ...entry, Title: suggest(entry.Purpose, entry.Files) };
  const [detail, setDetail] = useState(null);
  const [used, setUsed] = useState(() => details(original, note));
  const [issue, setIssue] = useState(null);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [rejects, setRejects] = useState([]);
  const [undo, setUndo] = useState(null);
  const [dismiss, setDismiss] = useState({});
  const [busy, setBusy] = useState(false);
  const [drag, setDrag] = useState(false);
  const dirty = useRef(false),
    saving = useRef(false),
    picker = useRef(null),
    uploads = useRef(Promise.resolve());
  const [target, focusAt] = useState(
    step === 1 && !editing
      ? { id: "Purpose-entry" }
      : step === 2
        ? { id: "Title-entry" }
        : null,
  );
  const focus = (id) => focusAt({ id });
  const second = note ? "Notes" : "Command";
  const names = {
    where: "Where it runs",
    notes: "Notes",
    setup: "Steps to do first",
    check: "How to check it works",
    undo: "How to undo it",
    type: "Type",
  };
  const available = Object.keys(names).filter((k) => !(note && k === "notes"));
  const keys = [
    ...available.filter((k) => used.includes(k)),
    ...e.Files.map((f) => f._id),
  ];
  function change(fields) {
    dirty.current = true;
    setIssue(null);
    setEntry({ ...e, ...fields });
  }
  function go(next, id) {
    setStep(next);
    setIssue(null);
    focus(id ?? [null, "Purpose-entry", "Title-entry", "extras"][next]);
  }
  useLayoutEffect(() => {
    if (!target || !root.isConnected) return;
    const node = document.getElementById(target.id);
    if (!node) return;
    const control = node.matches("input,textarea,select,button")
      ? node
      : node.querySelector("input:not([type=file]),textarea,select,button");
    if (target.line && control) return selectLine(control, target.line);
    control?.focus();
    if (control?.name === "Title") control.select();
  }, [target]);
  function fail(problem) {
    go(problem.step, problem.id);
    if (problem.detail) setDetail(problem.detail);
    setIssue(problem);
  }
  function next() {
    if (!content(e)) return fail(validate(e));
    go(2);
  }
  function show(key) {
    let id = idFor(key);
    const g = groups.indexOf(key);
    if (g >= 0) {
      const rows = e.Steps[g].length ? e.Steps[g] : [item()];
      if (!e.Steps[g].length) setEntry({ ...e, Steps: e.Steps.with(g, rows) });
      id = "Text-" + rows[0]._id;
    }
    if (typeof key === "string") setUsed([...new Set([...used, key])]);
    setDetail(key);
    go(3, id);
  }
  function addFile() {
    const file = item();
    setEntry({ ...e, Files: [...e.Files, file] });
    show(file._id);
  }
  function addFiles(files, dropped = false) {
    if (!files.length || saving.current) return;
    const list = Array.from(files);
    uploads.current = uploads.current.then(async () => {
      const { accepted, errors } = await readFiles(list);
      setRejects(errors);
      if (!accepted.length) return;
      dirty.current = true;
      flushSync(() =>
        setEntry((prev) => ({ ...prev, Files: prev.Files.concat(accepted) })),
      );
      setMessage("Added " + accepted.map((f) => f.Name).join(", ") + ".");
      if (!dropped && !saving.current) {
        if (step === 1) go(2);
        else show(accepted[0]._id);
      }
    });
  }
  async function save(shortcut = false) {
    if (saving.current) return;
    saving.current = true;
    setBusy(true);
    setError("");
    try {
      await uploads.current;
      const value = { ...latest.current };
      if (shortcut && !value.Title.trim())
        value.Title = suggest(value.Purpose, value.Files);
      const problem = validate(value);
      if (problem) {
        fail(problem);
        return;
      }
      const result = await persist(payload(value), root);
      if (result.error) {
        setError(result.error);
        return;
      }
      dirty.current = false;
      savedEntry(root, result.target);
      return;
    } catch {
      setError("Could not save. Check your connection and try again.");
    } finally {
      saving.current = false;
      setBusy(false);
    }
  }
  root.closest("main").hasDraft = () => dirty.current;
  const latest = useRef(e);
  latest.current = e;
  function keydown(event) {
    if (saving.current) return;
    if (event.isComposing || event.keyCode === 229) return;
    const key = event.key,
      mod = event.ctrlKey || event.metaKey;
    if (mod && key.toLowerCase() === "s") {
      event.preventDefault();
      save(true);
      return;
    }
    if (key !== "Enter") return;
    if (mod) {
      event.preventDefault();
      step === 1 && !editing ? next() : save();
      return;
    }
    if (event.shiftKey || step === 3 || event.target.closest(".steps")) return;
    const action = enterAction(event.target.name, event.target.value);
    if (!action) return;
    if (editing && action === "next") return;
    event.preventDefault();
    if (action === "focus") focus(second + "-entry");
    if (action === "next") next();
    if (action === "save") save();
  }
  useEffect(() => {
    const warn = (event) => {
      if (dirty.current) {
        event.preventDefault();
        event.returnValue = true;
      }
    };
    const paste = (event) => {
      if (
        event.target.closest("input,textarea,select,[contenteditable]") ||
        e.Command ||
        note
      )
        return;
      const text = event.clipboardData.getData("text/plain");
      if (text) {
        event.preventDefault();
        change({ Command: text });
        go(1, e.Purpose ? "Command-entry" : "Purpose-entry");
      }
    };
    const over = (event) => {
      if (event.dataTransfer.types.includes("Files")) {
        event.preventDefault();
        setDrag(true);
      }
    };
    const leave = (event) => {
      if (!event.relatedTarget) setDrag(false);
    };
    const drop = (event) => {
      event.preventDefault();
      setDrag(false);
      addFiles(event.dataTransfer.files, true);
    };
    const handlers = {
      beforeunload: warn,
      paste,
      keydown,
      dragover: over,
      dragleave: leave,
      drop,
    };
    const active = {};
    for (const [key, fn] of Object.entries(handlers)) {
      active[key] = (ev) => {
        if (
          (root.isConnected && root.getClientRects().length) ||
          key === "beforeunload"
        )
          fn(ev);
      };
      window.addEventListener(key, active[key]);
    }
    return () => {
      for (const [key, fn] of Object.entries(active))
        window.removeEventListener(key, fn);
    };
  });
  function updateGroup(g, rows) {
    change({ Steps: e.Steps.with(g, rows) });
  }
  function remember(text, restore) {
    setUndo({ text, restore });
    setMessage("");
  }
  function removeRow(g, i) {
    const row = e.Steps[g][i];
    updateGroup(g, e.Steps[g].toSpliced(i, 1));
    remember("Step removed.", () => ({
      Steps: latest.current.Steps.with(
        g,
        reinsert(latest.current.Steps[g], i, row),
      ),
    }));
    focus("undo-action");
  }
  function remove(key) {
    const g = groups.indexOf(key);
    if (typeof key === "number") {
      const index = e.Files.findIndex((f) => f._id === key);
      const file = e.Files[index];
      change({ Files: e.Files.toSpliced(index, 1) });
      remember("File removed.", () => ({
        Files: reinsert(latest.current.Files, index, file),
      }));
    } else {
      const fields =
        key === "where"
          ? { Server: "", Platforms: [], Drawing: "", Color: "" }
          : key === "notes"
            ? { Notes: "" }
            : key === "type"
              ? { Type: "General" }
              : { Steps: e.Steps.with(g, []) };
      const prior = e;
      change(fields);
      setUsed(used.filter((k) => k !== key));
      remember(names[key] + " removed.", () => {
        const now = latest.current;
        setUsed((list) => [...new Set([...list, key])]);
        if (g >= 0)
          return {
            Steps: now.Steps.with(
              g,
              restoreGroup(prior.Steps[g], now.Steps[g]),
            ),
          };
        if (key === "notes")
          return { Notes: [prior.Notes, now.Notes].filter(Boolean).join("\n") };
        if (key === "where")
          return {
            Server: prior.Server,
            Drawing: prior.Drawing,
            Color: prior.Color,
            Platforms: [...new Set([...prior.Platforms, ...now.Platforms])],
          };
        return { Type: prior.Type };
      });
    }
    setDetail(null);
    focus("undo-action");
  }
  function applyOffer(command, rows = [], comment = "") {
    const description = [e.CommandDescription, comment]
      .filter(Boolean)
      .join("\n");
    const ids = new Set(rows.map((r) => r._id));
    const before = e.Command;
    const steps = e.Steps.with(0, [...e.Steps[0], ...rows]);
    if (rows.length) setUsed([...new Set([...used, "setup"])]);
    change({ Command: command, CommandDescription: description, Steps: steps });
    remember(rows.length ? "Commands split." : "Prompt removed.", () => {
      const now = latest.current;
      const keep = now.Steps[0].filter(
        (r) => !ids.has(r._id) || !rows.includes(r),
      );
      if (!keep.length && rows.length && !used.includes("setup"))
        setUsed((list) => list.filter((k) => k !== "setup"));
      return {
        CommandDescription:
          now.CommandDescription === description
            ? e.CommandDescription
            : now.CommandDescription,
        Command: now.Command === command ? before : before + "\n" + now.Command,
        Steps: now.Steps.with(0, keep),
      };
    });
    focus(rows.length ? "Command-" + rows[0]._id : "undo-action");
  }
  const offer =
    !note && ((!original.ID && !duplicate) || e.Command !== original.Command);
  const prompt = offer && !dismiss.prompt && /^\$ /m.test(e.Command);
  const split = !note && !prompt && !dismiss.split && splitCommands(e.Command);
  function summary(key) {
    if (key === "where")
      return [e.Server, ...e.Platforms].filter(Boolean).join(", ");
    if (key === "type") return e.Type;
    if (key === "notes") return short(e.Notes);
    if (typeof key === "number")
      return e.Files.find((f) => f._id === key).Path || "File";
    const rows = e.Steps[groups.indexOf(key)].filter(hasText);
    return rows.length === 1
      ? short(rows[0].Text || rows[0].Command)
      : rows.length
        ? rows.length + " steps"
        : "";
  }
  function panel(key) {
    const g = groups.indexOf(key);
    if (g >= 0)
      return (
        <Steps
          rows={e.Steps[g]}
          change={(rows) => updateGroup(g, rows)}
          remove={(i) => removeRow(g, i)}
          focus={focus}
        />
      );
    if (key === "where")
      return <Where entry={e} change={change} {...options} />;
    if (key === "notes")
      return <Field label="Notes" name="Notes" lines row={e} change={change} />;
    if (key === "type")
      return (
        <label>
          Type
          <select
            id="type"
            name="Type"
            value={e.Type}
            onChange={(ev) => change({ Type: ev.target.value })}
          >
            {options.types.map((t) => (
              <option key={t}>{t}</option>
            ))}
          </select>
        </label>
      );
    const i = e.Files.findIndex((f) => f._id === key);
    return (
      <FileFields
        row={e.Files[i]}
        change={(patch) =>
          change({ Files: e.Files.with(i, { ...e.Files[i], ...patch }) })
        }
        issue={issue}
      />
    );
  }
  const status = (
    <>
      {message && <p role="status">{message}</p>}
      {rejects.length > 0 && (
        <div role="alert">
          {rejects.map((msg, i) => (
            <p key={i}>{msg}</p>
          ))}
        </div>
      )}
      {undo && (
        <div role="status" className="actions">
          {undo.text}
          <Button
            id="undo-action"
            onClick={() => {
              const patch = undo.restore();
              if (
                (patch.Server !== undefined &&
                  e.Server &&
                  patch.Server !== e.Server) ||
                (patch.Type && e.Type !== "General" && patch.Type !== e.Type)
              ) {
                setError(
                  "Clear the replacement value before undoing this removal.",
                );
                return;
              }
              change(patch);
              setError("");
              setUndo(null);
              focus(
                step === 1
                  ? second + "-entry"
                  : step === 2
                    ? "Title-entry"
                    : "extras",
              );
            }}
          >
            Undo
          </Button>
        </div>
      )}
    </>
  );
  // Keep the action row above mobile keyboards that resize only the visual viewport.
  useEffect(() => {
    const viewport = window.visualViewport;
    if (!viewport) return;
    function adjust() {
      const offset =
        viewport.scale === 1
          ? Math.max(
              0,
              window.innerHeight - viewport.height - viewport.offsetTop,
            )
          : 0;
      root.style.setProperty("--keyboard", offset + "px");
    }
    adjust();
    viewport.addEventListener("resize", adjust);
    viewport.addEventListener("scroll", adjust);
    return () => {
      viewport.removeEventListener("resize", adjust);
      viewport.removeEventListener("scroll", adjust);
    };
  }, []);
  function actions(children) {
    return (
      <>
        {status}
        <div className="actionBar">
          {error && <p role="alert">{error}</p>}
          <div className="actions go">
            {children}
            <a href={root.dataset.cancel}>Cancel</a>
          </div>
        </div>
      </>
    );
  }
  const saveButton = (
    <Button className="primary" onClick={() => save()}>
      {busy ? "Saving…" : "Save"}
    </Button>
  );
  const addFilesButtons = (
    <>
      <Button onClick={() => picker.current.click()}>Choose a file</Button>
      <Button onClick={addFile}>Write a file</Button>
    </>
  );
  const withSetup = e.Steps[0].length > 0;
  const sequence = editing || withSetup || !!e.CommandDescription;
  const description = (e.Purpose || e[second]) && (
    <>
      {e.Purpose && <strong>{short(e.Purpose)}</strong>}
      {e.Purpose && e[second] && <br />}
      {note ? short(e.Notes) : <code className="mono">{short(e.Command)}</code>}
    </>
  );
  return (
    <form onSubmit={(ev) => ev.preventDefault()} autoComplete="off">
      <fieldset disabled={busy} className="flow">
        <input
          hidden
          type="file"
          multiple
          ref={picker}
          aria-label="Choose files"
          onChange={(ev) => {
            addFiles(ev.target.files);
            ev.target.value = "";
          }}
        />
        {e.Files.map((file) =>
          step === 3 && detail === file._id ? null : (
            <SecretWarning
              key={file._id}
              file={file.Name || "File"}
              text={file.Contents}
              onJump={(line) => {
                show(file._id);
                focusAt({ id: "Contents-" + file._id, line });
              }}
            />
          ),
        )}
        {drag && <div className="drop">Drop files to add them</div>}
        <ol>
          <Stage
            number={1}
            current={step}
            title="Finish the sentence"
            summary={description}
            enabled
            open={() => go(1)}
          >
            <div className={sequence ? "sequence" : "sentence"}>
              <Field
                name="Purpose"
                label={note ? "Topic" : sequence ? "Purpose" : "To"}
                lines
                row={e}
                issue={issue}
                change={change}
                placeholder={
                  note ? "such as router access" : "such as check disk space"
                }
              />
              {withSetup && (
                <section>
                  <h3>Steps to do first</h3>
                  {panel("setup")}
                </section>
              )}
              {!note &&
                (withSetup || (sequence && e.CommandDescription != null)) && (
                  <Field
                    name="CommandDescription"
                    label="Main command description"
                    placeholder="Optional"
                    lines
                    row={e}
                    change={change}
                  />
                )}
              <Field
                key={second}
                name={second}
                label={note ? "Note" : sequence ? "Main command" : "run"}
                lines
                mono={!note}
                row={e}
                change={change}
                placeholder={note ? "such as use port 8443" : "such as df -h"}
              />
            </div>
            {prompt ? (
              <div className="offer" role="status">
                The $ is a prompt, not part of the command.
                <div className="actions">
                  <Button onClick={() => applyOffer(stripPrompts(e.Command))}>
                    Remove the $
                  </Button>
                  <Button
                    className="link"
                    onClick={() => setDismiss({ ...dismiss, prompt: true })}
                  >
                    Keep it
                  </Button>
                </div>
              </div>
            ) : split ? (
              <div className="offer" role="status">
                Move{" "}
                {split.setup.length === 1
                  ? "the first command"
                  : "the first " + split.setup.length + " commands"}{" "}
                to setup steps? The last command stays here.
                <div className="actions">
                  <Button
                    onClick={() =>
                      applyOffer(
                        split.last,
                        split.setup.map(item),
                        split.description,
                      )
                    }
                  >
                    Split into steps
                  </Button>
                  <Button
                    className="link"
                    onClick={() => setDismiss({ ...dismiss, split: true })}
                  >
                    Keep together
                  </Button>
                </div>
              </div>
            ) : null}
            {!e.CommandDescription && !e[note ? "Command" : "Notes"] && (
              <Button
                className="link"
                onClick={() => {
                  change(swap(e));
                  setNote(!note);
                  focus(note ? "Command-entry" : "Notes-entry");
                }}
              >
                {note ? "I have a command" : "No command, just a note"}
              </Button>
            )}
            {!content(e) && (
              <div className="start">
                <h3>Start with a file</h3>
                <div className="actions">{addFilesButtons}</div>
                <Button className="link" onClick={() => show("setup")}>
                  Start with setup steps
                </Button>
              </div>
            )}
            {actions(
              editing ? (
                saveButton
              ) : (
                <>
                  <Button className="primary" onClick={next}>
                    Next
                  </Button>
                  <Button className="quickSave" onClick={() => save()}>
                    {busy ? "Saving…" : "Save"}
                  </Button>
                </>
              ),
            )}
          </Stage>
          <Stage
            number={2}
            current={step}
            title="Name it"
            summary={
              step === 1 && !named
                ? null
                : e.Title && (
                    <span className="art-summary">
                      <Job entry={e} />
                      {short(e.Title)}
                    </span>
                  )
            }
            enabled={content(e) && (step !== 1 || named || !!keys.length)}
            open={() => go(2)}
          >
            <Field
              label="What should it be called?"
              name="Title"
              row={e}
              issue={issue}
              change={(patch) => {
                setNamed(true);
                change(patch);
              }}
              onPaste={(ev) => {
                const text = ev.clipboardData.getData("text/plain");
                if (!/[\r\n]/.test(text)) return;
                ev.preventDefault();
                const input = ev.target;
                input.setRangeText(
                  singleLine(text),
                  input.selectionStart,
                  input.selectionEnd,
                  "end",
                );
                setNamed(true);
                change({ Title: input.value });
              }}
            />
            <PictureChooser entry={e} change={change} />
            {!named && e.Title && (
              <small>
                {e.Purpose.trim()
                  ? "Suggested from the purpose."
                  : "Suggested from the file name."}{" "}
                Change it if you like.
              </small>
            )}
            {actions(
              <>
                {saveButton}
                <Button onClick={() => go(3)}>Add details</Button>
              </>,
            )}
          </Stage>
          <Stage
            number={3}
            current={step}
            title="Add details (optional)"
            summary={
              keys.length > 0 && (
                <span className="art-summary">
                  <SummaryDevice entry={e} systems={options.systems} />
                  {keys
                    .map(
                      (k) =>
                        names[k] ||
                        e.Files.find((f) => f._id === k).Name ||
                        "File",
                    )
                    .join(", ")}
                </span>
              )
            }
            enabled={content(e) && (editing || !!keys.length)}
            open={() => go(3)}
          >
            <div id="extras">
              <h2>Anything else?</h2>
              {keys.map((key) => {
                const label =
                  names[key] ||
                  e.Files.find((f) => f._id === key).Name ||
                  "New file";
                return (
                  <section key={key} className="part">
                    <header>
                      <div>
                        <h3>{label}</h3>
                        {detail !== key && (
                          <small className="art-summary">
                            {key === "where" && (
                              <SummaryDevice
                                entry={e}
                                systems={options.systems}
                              />
                            )}
                            {summary(key) || "Empty"}
                          </small>
                        )}
                      </div>
                      {detail === key ? (
                        <Button
                          className="link remove"
                          aria-label={"Remove " + label}
                          onClick={() => remove(key)}
                        >
                          Remove
                        </Button>
                      ) : (
                        <Button
                          className="link"
                          aria-label={"Change: " + label}
                          onClick={() => show(key)}
                        >
                          Change
                        </Button>
                      )}
                    </header>
                    {detail === key && panel(key)}
                  </section>
                );
              })}
              {[
                ["Entry details", ["where", "notes", "type"]],
                ["Instructions", groups],
                ["Files", []],
              ].map(([label, options]) => {
                const choices = options.filter(
                  (k) => available.includes(k) && !keys.includes(k),
                );
                if (options.length && !choices.length) return null;
                return (
                  <div className="choices" key={label}>
                    <h3>{label}</h3>
                    <div className="actions">
                      {choices.map((k) => (
                        <Button key={k} onClick={() => show(k)}>
                          {names[k]}
                        </Button>
                      ))}
                      {!options.length && addFilesButtons}
                    </div>
                  </div>
                );
              })}
            </div>
            {actions(saveButton)}
          </Stage>
        </ol>
        {!step && actions(saveButton)}
      </fieldset>
    </form>
  );
}
globalThis.mountEditor = (pane) => {
  const root = pane.querySelector("#editor");

  const original = draft(JSON.parse(root.dataset.entry));
  const duplicate = location.pathname === "/duplicate";
  const editing = Boolean(original.ID && !duplicate);
  const options = JSON.parse(root.dataset.options);

  const app = createRoot(root);
  app.render(<Editor {...{ root, original, duplicate, editing, options }} />);
  pane.dispose = () => app.unmount();
};
