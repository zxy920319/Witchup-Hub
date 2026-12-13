export function language() {
  try {
    return localStorage.getItem("witchup-language") || navigator.language;
  } catch {
    return navigator.language;
  }
}
export const zh = language().startsWith("zh");
export const t = (en: string, cn: string) => (zh ? cn : en);
