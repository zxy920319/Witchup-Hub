export function publicationDiff(
  old: string,
  draft: string,
): { removed: string[]; added: string[]; unchanged: boolean };
