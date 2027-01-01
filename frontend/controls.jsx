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
