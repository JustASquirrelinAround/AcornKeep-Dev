import React, { useState } from "react";
import art, { shape, picture } from "./art.js";
function Icon({ id, color = "" }) {
  return (
    <svg className={"art " + color} aria-hidden="true">
      <use href={"/art.svg#" + id} />
    </svg>
  );
}
export function Job({ entry }) {
  const id = picture(entry);
  return (
    <span className="job" data-picture={id}>
      <Icon id={"job-" + id} />
    </span>
  );
}
function Device({ system }) {
  return (
    <Icon id={"machine-" + shape(system)} color={system.Color || "brown"} />
  );
}
const normalize = (name) => name.trim().toLowerCase().replace(/\s+/g, " ");
function lookup(entry, systems) {
  return systems.find((s) => normalize(s.Name) === normalize(entry.Server));
}
function current(entry, systems) {
  return (
    lookup(entry, systems) || {
      ...entry,
      Name: entry.Server,
      Platform: entry.Platforms.length === 1 ? entry.Platforms[0] : "",
    }
  );
}
export function SummaryDevice({ entry, systems }) {
  return entry.Server.trim() ? (
    <Device system={current(entry, systems)} />
  ) : null;
}
function Choices({ title, items, value, onChange, kind, color }) {
  return (
    <fieldset
      className={"tiles " + (kind === "colors" ? kind : kind + "-options")}
    >
      <legend>{title}</legend>
      {items.map((item) => (
        <label className={kind === "colors" ? item.id : ""} key={item.id}>
          <input
            name={kind}
            onFocus={(e) =>
              e.target.closest("label").scrollIntoView({ block: "nearest" })
            }
            type="radio"
            value={item.id}
            checked={value === item.id}
            onChange={() => onChange(item.id)}
          />
          {kind !== "colors" && (
            <Icon id={kind + "-" + item.id} color={color} />
          )}
          {item.label}
        </label>
      ))}
    </fieldset>
  );
}
export function PictureChooser({ entry, change }) {
  const [open, setOpen] = useState(false);
  return (
    <div>
      <div className="art-summary picture-preview">
        <Job entry={entry} />
        <span>
          {entry.Picture ? "Selected" : "Automatic"} ·{" "}
          {art.pictures.find((item) => item.id === picture(entry))?.label}
        </span>
        <button
          type="button"
          className="link"
          aria-expanded={open}
          onClick={() => setOpen(!open)}
        >
          Change picture
        </button>
        {open && entry.Picture && (
          <button
            type="button"
            className="link"
            onClick={() => change({ Picture: "" })}
          >
            Use automatic picture
          </button>
        )}
      </div>
      {open && (
        <Choices
          title="Entry picture"
          kind="job"
          items={art.pictures}
          value={picture(entry)}
          onChange={(Picture) => change({ Picture })}
        />
      )}
    </div>
  );
}
export function MachineChooser({ entry, change, systems }) {
  const found = lookup(entry, systems);
  const [add, setAdd] = useState(!!entry.Server && !found);
  const [filter, setFilter] = useState("");
  const [custom, setCustom] = useState(false);
  const visible = systems.filter((s) =>
    normalize(s.Name).includes(normalize(filter)),
  );
  const system = current(entry, systems);
  function select(Server) {
    setAdd(false);
    setFilter("");
    setCustom(false);
    change({ Server, Drawing: "", Color: "" });
  }
  return (
    <div id="Server-entry">
      {systems.length > 8 && (
        <label>
          Find a machine
          <input
            type="search"
            value={filter}
            onChange={(e) => setFilter(e.target.value)}
          />
        </label>
      )}
      <fieldset className="tiles machines">
        <legend>Machine</legend>
        <label>
          <input
            type="radio"
            name="system"
            checked={!entry.Server && !add}
            onChange={() => select("")}
          />
          No machine
        </label>
        {visible.map((s) => (
          <label key={s.ID}>
            <input
              type="radio"
              name="system"
              checked={!add && found === s}
              onChange={() => select(s.Name)}
            />
            <Device system={s} />
            {s.Name}
          </label>
        ))}
      </fieldset>
      {!visible.length && filter && <p>No matching machines.</p>}
      {!add ? (
        <button
          type="button"
          onClick={() => {
            select(filter.trim());
            setAdd(true);
          }}
        >
          Add a machine
        </button>
      ) : (
        <>
          <label>
            Machine name
            <input
              name="Server"
              autoFocus
              autoComplete="off"
              value={entry.Server}
              onChange={(e) => change({ Server: e.target.value })}
            />
          </label>
          {found ? (
            <p>Using the existing machine, {found.Name}.</p>
          ) : (
            <>
              <div className="art-summary">
                <Device system={system} />
                <button
                  type="button"
                  className="link"
                  aria-expanded={custom}
                  onClick={() => setCustom(!custom)}
                >
                  Change drawing
                </button>
              </div>
              {custom && (
                <>
                  <Choices
                    title="Machine drawing"
                    kind="machine"
                    items={art.machines}
                    value={shape(system)}
                    color={entry.Color || "brown"}
                    onChange={(Drawing) => change({ Drawing })}
                  />
                  <Choices
                    title="Color"
                    kind="colors"
                    items={art.colors}
                    value={entry.Color || "brown"}
                    onChange={(Color) => change({ Color })}
                  />
                  <button
                    type="button"
                    className="link"
                    onClick={() => change({ Drawing: "", Color: "" })}
                  >
                    Use automatic drawing
                  </button>
                </>
              )}
            </>
          )}
        </>
      )}
    </div>
  );
}
