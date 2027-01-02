export async function persist(entry, root) {
  const send = () =>
    fetch("/save", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "X-CSRF-Token": root.dataset.csrf,
      },
      body: JSON.stringify(entry),
    });
  let response = await send();
  if (response.status === 403) {
    const current = await fetch("/csrf", {
      mode: "same-origin",
      redirect: "manual",
    });
    if (!current.ok)
      return {
        error: "Sign in in another tab, then return here and select Save.",
      };
    root.dataset.csrf = await current.text();
    response = await send();
  }
  const result = (await response.text()).trim();
  if (!response.ok) return { error: result };
  if (!/^\d+$/.test(result)) throw Error();
  const target = new URL("/entry", location.origin);
  target.searchParams.set("id", result);
  const previous = new URLSearchParams(location.search);
  for (const key of ["q", "page", "more", "machine", "notes"])
    for (const value of previous.getAll(key))
      target.searchParams.append(key, value);
  return { target };
}
