export interface PassageSource {
  name: string;
  address: string | null;
}

export function passageSource(source: string): PassageSource {
  const parts = source.match(/^(.+) \((https:\/\/[^\s()]+)\)$/);
  return parts ? { name: parts[1], address: parts[2] } : { name: source, address: null };
}
