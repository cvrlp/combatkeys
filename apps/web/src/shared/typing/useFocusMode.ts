import { useEffect, useState } from "react";

export function useFocusMode(active: boolean): () => void {
  const [revealed, setRevealed] = useState(false);
  const hidden = active && !revealed;

  useEffect(() => {
    const onMouseMove = (e: MouseEvent) => {
      if (e.movementX === 0 && e.movementY === 0) return;
      setRevealed(true);
    };
    window.addEventListener("mousemove", onMouseMove);
    return () => window.removeEventListener("mousemove", onMouseMove);
  }, []);

  useEffect(() => {
    if (!hidden) return;
    const root = document.documentElement;
    root.dataset.typing = "";
    return () => {
      delete root.dataset.typing;
    };
  }, [hidden]);

  return () => setRevealed(false);
}
