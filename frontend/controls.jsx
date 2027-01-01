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
  const Tag = lines ? "textarea" : "input";
  return (
    <label>
      <span>{label}</span>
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
              confirm(
                "This edit may change some mixed line endings. Continue?",
              ),
            ),
          })
        }
      />
      {error && (
        <span role="alert" id={id + "-error"}>
          {error}
        </span>
      )}
      {children}
    </label>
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
        {servers?.map((server) => (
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
