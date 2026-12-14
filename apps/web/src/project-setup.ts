export function suggestProject(idea: string, keys: string[]) {
  const name = Array.from(idea.trim().split(/[。！？!?\n]/)[0])
    .slice(0, 80)
    .join("");
  const words = name.toUpperCase().match(/[A-Z][A-Z0-9]*/g) ?? [];
  const base = (
    words.length > 1 ? words.map((w) => w[0]).join("") : words[0] || "PR"
  ).slice(0, 12);
  const used = new Set(keys);
  let key = base.length < 2 ? base + "1" : base;
  for (let i = 2; used.has(key); i++)
    key = base.slice(0, 16 - String(i).length) + i;
  return { name, key };
}
