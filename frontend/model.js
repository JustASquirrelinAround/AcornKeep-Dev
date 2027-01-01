export const filled = (s) => Boolean(s?.trim());
let sequence = 0;
export const item = (fields = {}) => ({ ...fields, _id: ++sequence });
export function draft(entry) {
  return {
    ...entry,
    Platforms: entry.Platforms ?? [],
    Files: (entry.Files ?? []).map(item),
    Steps: entry.Steps.map((group) => (group ?? []).map(item)),
  };
}
export const hasText = (row) =>
  Object.entries(row).some(
    ([key, value]) => !key.startsWith("_") && filled(value),
  );
export const content = (e) =>
  [e.Command, e.Purpose, e.Notes].some(filled) ||
  e.Files.some(hasText) ||
  e.Steps.some((group) => group.some(hasText));
export const initialStep = (e, duplicate) => (duplicate ? 2 : e.ID ? 0 : 1);
