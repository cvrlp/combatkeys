const NAME_CHANGE_GAP_MS = 30 * 24 * 60 * 60 * 1000;

export function nextNameChange(nameChangedAt: string | null): Date | null {
  if (nameChangedAt === null) return null;
  return new Date(Date.parse(nameChangedAt) + NAME_CHANGE_GAP_MS);
}
