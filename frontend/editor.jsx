import React from "react";
import { createRoot } from "react-dom/client";
export function mount(element, Editor) {
  createRoot(element).render(<Editor />);
}
