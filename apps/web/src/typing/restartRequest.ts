const RESTART_REQUEST = "combatkeys:restart";

export function requestRestart() {
  window.dispatchEvent(new Event(RESTART_REQUEST));
}

export function onRestartRequest(listener: () => void) {
  window.addEventListener(RESTART_REQUEST, listener);
  return () => window.removeEventListener(RESTART_REQUEST, listener);
}
