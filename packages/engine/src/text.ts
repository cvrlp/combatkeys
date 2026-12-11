const REPLACEMENTS: ReadonlyArray<readonly [RegExp, string]> = [
  [/[\u2018\u2019]/g, "'"],
  [/[\u201C\u201D]/g, '"'],
  [/[\u2013\u2014]/g, "-"],
  [/\u2026/g, "..."],
  [/\u00A0/g, " "],
];

export function normalizeText(raw: string): string {
  let text = raw;
  for (const [pattern, replacement] of REPLACEMENTS) {
    text = text.replace(pattern, replacement);
  }
  text = text.replace(/\s+/g, " ").trim();

  for (let i = 0; i < text.length; i++) {
    const char = text.charAt(i);
    if (!isPrintableAscii(char)) {
      throw new Error(`Untypeable character "${char}" at index ${i}`);
    }
  }
  return text;
}

export function isPrintableAscii(char: string): boolean {
  if (char.length !== 1) return false;
  const code = char.charCodeAt(0);
  return code >= 0x20 && code <= 0x7e;
}
