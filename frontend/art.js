import art from "../web/art.json" with { type: "json" };
export default art;
const compile = (rules) =>
  rules.map(([id, pattern]) => [id, new RegExp(pattern)]);
const machines = compile(art.machineRules),
  pictures = compile(art.pictureRules);
export function shape({ Drawing, Name, Platform }) {
  if (Drawing) return Drawing;
  const name = Name.toLowerCase();
  const words = name.replace(/[^a-z]+/g, " ").trim(),
    numbers = name.replace(/[^a-z0-9]+/g, " ").trim();
  return (
    machines.find(([, re]) => re.test(words) || re.test(numbers))?.[0] ||
    art.platforms[Platform] ||
    "mini"
  );
}
export function picture(e) {
  if (e.Picture) return e.Picture;
  if (e.Type === "Scheduled job") return "clock";
  if (!e.Command) return e.Files.length ? "folder" : "note";
  const text = (e.Title + " " + e.Command).toLowerCase();
  return pictures.find(([, re]) => re.test(text))?.[0] || "prompt";
}
