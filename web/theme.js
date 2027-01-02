try {
  document.documentElement.dataset.theme =
    localStorage.theme ||
    (matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light");
} catch {}

// Resolve the layout before the stylesheet and the deferred application load.
window.akView = (() => {
  const phone = matchMedia(
    "(pointer: coarse) and (max-width: 720px), (pointer: coarse) and (max-width: 960px) and (max-height: 500px)",
  );
  const narrow = matchMedia("(max-width: 720px)");
  const choices = {};
  function apply(choice) {
    // The old phone key belongs to narrow windows. Touch phones start in Notebook.
    const key = phone.matches ? "touch" : narrow.matches ? "phone" : "desktop";
    if (choice) choices[key] = choice;
    try {
      if (choice) localStorage.setItem("ak-view-" + key, choice);
      else choices[key] ??= localStorage.getItem("ak-view-" + key);
    } catch {}
    const view = choices[key];
    document.documentElement.dataset.view = ["notebook", "command"].includes(
      view,
    )
      ? view
      : key === "desktop"
        ? "command"
        : "notebook";
  }
  apply();
  return { phone, narrow, apply };
})();
