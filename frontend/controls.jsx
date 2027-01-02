import React, { useLayoutEffect, useRef } from "react";
export function Button({ children, ...props }) {
  return (
    <button type="button" {...props}>
      {children}
    </button>
  );
}
export function Stage({
  number,
  current,
  title,
  summary,
  enabled,
  open,
  children,
}) {
  const active = number === current;
  return (
    <li aria-current={active ? "step" : undefined}>
      <span aria-hidden="true" className="number">
        {number}
      </span>
      <div>
        {active ? (
          children
        ) : (
          <header>
            <div className="summary">{summary || <h2>{title}</h2>}</div>
            {enabled && (
              <Button
                className="link"
                aria-label={(summary ? "Change: " : "Add: ") + title}
                onClick={open}
              >
                {summary ? "Change" : "Add"}
              </Button>
            )}
          </header>
        )}
      </div>
    </li>
  );
}
import { display, restore } from "./model.js";
export function selectLine(box, line) {
  box.focus({ preventScroll: true });
  box.setSelectionRange(...lineOffsets(box.value, line));
  const map = box.parentElement.querySelector(".line-map");
  const span = map?.querySelector('[data-line="' + line + '"]');
  if (map) {
    const y = span
      ? span.offsetTop
      : (line - 1) * parseFloat(getComputedStyle(box).lineHeight);
    box.scrollTop = y - box.clientHeight / 2;
    box.scrollLeft = 0;
  }
  box.scrollIntoView({ block: "center" });
}

export const SecretWarning = React.memo(function SecretWarning({
  text,
  file,
  onJump,
}) {
  const warning = warningParts(text);
  if (!warning.length) return null;
  return (
    <span className="secret-warning" role="status">
      {file && file + " · "}
      {warning.map(({ text, line }, i) =>
        line ? (
          <button
            type="button"
            key={i}
            className="warning-link"
            title={"Go to line " + line}
            onClick={() => onJump(line)}
          >
            {text}
          </button>
        ) : (
          text
        ),
      )}
      Check before sharing. Other secrets may be missed.
    </span>
  );
});
export function Field({
  label,
  name,
  row,
  change,
  issue,
  lines = false,
  mono = false,
  children,
  ...props
}) {
  const ref = useRef(null);
  const raw = row[name] ?? "";
  const value = display(raw);
  const id = name + "-" + (row._id ?? "entry");
  const error = issue?.id === id ? issue.message : null;
  useLayoutEffect(() => {
    if (!lines || name === "Contents") return;
    const box = ref.current;
    function fit() {
      box.style.height = "auto";
      box.style.height = box.scrollHeight + 4 + "px";
    }
    fit();
    window.addEventListener("resize", fit);
    return () => window.removeEventListener("resize", fit);
  }, [value, lines, name]);
  // A non-interactive mirror follows soft wrapping without changing textarea
  // values, selections, undo history or the bytes that will be saved.
  const mirror = useRef(null);
  const numbered = mono && (name === "Contents" || value.includes("\n"));
  useLayoutEffect(() => {
    if (!numbered) return;
    const box = ref.current,
      map = mirror.current;
    map.textContent = value + " ";
    numberLines(map);
    box.style.setProperty("--digits", map.style.getPropertyValue("--digits"));
    box.wrap = map.classList.contains("long-file") ? "off" : "soft";
    const sync = () => {
      const style = getComputedStyle(box);
      map.style.font = style.font;
      map.style.padding = style.padding;
      map.style.width = box.clientWidth + "px";
      map.style.height = box.clientHeight + "px";
      map.style.top = box.offsetTop + box.clientTop + "px";
      map.style.left = box.clientLeft + "px";
      map.scrollTop = box.scrollTop;
    };
    sync();
    const observer = new ResizeObserver(sync);
    observer.observe(box);
    box.addEventListener("scroll", sync);
    return () => {
      observer.disconnect();
      box.removeEventListener("scroll", sync);
      map.cleanup?.();
    };
  }, [numbered, value]);
  const Tag = lines ? "textarea" : "input";
  const control = (
    <Tag
      {...props}
      ref={ref}
      id={id}
      name={name}
      autoComplete="off"
      rows={lines ? 1 : undefined}
      spellCheck={mono ? false : undefined}
      className={mono ? "mono" : ""}
      aria-invalid={error ? true : undefined}
      aria-describedby={error ? id + "-error" : undefined}
      value={value}
      onChange={(ev) =>
        change({
          [name]: restore(raw, ev.target.value, () =>
            confirm("This edit may change some mixed line endings. Continue?"),
          ),
        })
      }
    />
  );
  return (
    <>
      {" "}
      <label>
        <span>{label}</span>
        {mono ? (
          <span className="code-input">
            {control}
            {numbered && (
              <span aria-hidden="true" className="line-map" ref={mirror} />
            )}
          </span>
        ) : (
          control
        )}

        {error && (
          <span role="alert" id={id + "-error"}>
            {error}
          </span>
        )}
        {children}
      </label>
      {lines && (
        <SecretWarning
          text={raw}
          onJump={(line) => selectLine(ref.current, line)}
        />
      )}
    </>
  );
}
export function Where({ entry, change, servers, platforms }) {
  return (
    <>
      <Field
        label="Server"
        name="Server"
        row={entry}
        change={change}
        spellCheck={false}
      />
      <div className="actions">
        {servers
          ?.filter((s) => s !== entry.Server)
          .map((server) => (
            <Button key={server} onClick={() => change({ Server: server })}>
              {server}
            </Button>
          ))}
      </div>
      <fieldset>
        <legend>Platform</legend>
        {platforms.map((platform) => {
          const selected = entry.Platforms.includes(platform);
          return (
            <label key={platform}>
              <input
                name="platform"
                type="checkbox"
                value={platform}
                checked={selected}
                onChange={() =>
                  change({
                    Platforms: selected
                      ? entry.Platforms.filter((p) => p !== platform)
                      : [...entry.Platforms, platform],
                  })
                }
              />
              {platform}
            </label>
          );
        })}
      </fieldset>
    </>
  );
}
import { item } from "./model.js";
export function Steps({ rows, change, remove, focus, issue }) {
  function insert(index) {
    const row = item();
    change(rows.toSpliced(index, 0, row));
    focus("Text-" + row._id);
  }
  function move(i, j) {
    change(rows.toSpliced(i, 1).toSpliced(j, 0, rows[i]));
    focus("Text-" + rows[i]._id);
  }
  return (
    <div className="steps">
      {rows.map((row, i) => {
        const patch = (fields) => change(rows.with(i, { ...row, ...fields }));
        const label = "step " + (i + 1);
        return (
          <section key={row._id}>
            <Field
              label={"Step " + (i + 1)}
              placeholder={
                row.Command || row._show ? "Description (optional)" : undefined
              }
              name="Text"
              lines
              row={row}
              change={patch}
              onKeyDown={(event) => {
                if (
                  event.key === "Enter" &&
                  !event.nativeEvent.isComposing &&
                  !event.shiftKey &&
                  !event.metaKey &&
                  !event.ctrlKey
                ) {
                  event.preventDefault();
                  insert(i + 1);
                }
              }}
            />
            {row.Command || row._show ? (
              <Field
                label="Command"
                name="Command"
                lines
                mono
                row={row}
                issue={issue}
                change={(fields) => patch({ ...fields, _show: true })}
              />
            ) : (
              <Button
                className="link"
                onClick={() => {
                  patch({ _show: true });
                  focus("Command-" + row._id);
                }}
              >
                Add its command
              </Button>
            )}
            <div className="actions">
              {rows.length > 1 && (
                <>
                  <Button
                    disabled={!i}
                    aria-label={"Move " + label + " up"}
                    onClick={() => move(i, i - 1)}
                  >
                    Move up
                  </Button>
                  <Button
                    disabled={i === rows.length - 1}
                    aria-label={"Move " + label + " down"}
                    onClick={() => move(i, i + 1)}
                  >
                    Move down
                  </Button>
                </>
              )}
              <Button
                className="link remove"
                aria-label={"Remove " + label}
                onClick={() => remove(i)}
              >
                Remove step
              </Button>
            </div>
          </section>
        );
      })}
      <Button onClick={() => insert(rows.length)}>Add step</Button>
    </div>
  );
}
export function FileFields({ row, change, issue }) {
  const field = (name, label, options = {}) => (
    <Field {...{ name, label, row, change, issue, ...options }} />
  );
  return (
    <>
      {field("Name", "File name")}
      {field("Path", "Where it goes", { spellCheck: false })}
      {field("Contents", "Contents", { lines: true, mono: true })}
      <details
        open={
          Boolean(row.Note || row.Syntax || row.Owner || row.Mode) || undefined
        }
      >
        <summary>More file details</summary>
        {field("Note", "Note", { lines: true })}
        {field("Syntax", "Syntax")}
        <div className="pair">
          {field("Owner", "Owner")}
          {field("Mode", "Permission mode")}
        </div>
      </details>
    </>
  );
}
