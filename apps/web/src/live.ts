import { useEffect, useLayoutEffect, useRef } from "react";

type Listener = (domain: string) => void;
const listeners = new Set<Listener>();
let stop: (() => void) | undefined;
function connectHub() {
  let closed = false,
    socket: WebSocket | undefined,
    retry = 0,
    handshake = 0,
    delay = 1000,
    healthy = false;
  const emit = (domain: string) => {
    if (!document.hidden) listeners.forEach((fn) => fn(domain));
  };
  function retryLater() {
    if (closed) return;
    healthy = false;
    clearTimeout(handshake);
    retry = window.setTimeout(connect, delay + Math.random() * 500);
    delay = Math.min(delay * 2, 30000);
  }
  function connect() {
    if (closed || !window.WebSocket) return;
    try {
      const ws = new WebSocket(
        (location.protocol === "https:" ? "wss://" : "ws://") +
          location.host +
          "/app/board/stream",
      );
      socket = ws;
      handshake = window.setTimeout(() => ws.close(), 12000);
      ws.onmessage = (e) => {
        if (closed) return;
        if (e.data === "sync") {
          healthy = true;
          delay = 1000;
          clearTimeout(handshake);
        }
        if (healthy) emit(e.data);
      };
      ws.onclose = retryLater;
    } catch {
      retryLater();
    }
  }
  const recover = () => {
    if (!document.hidden) {
      emit("sync");
      if (socket?.readyState === 3) {
        clearTimeout(retry);
        connect();
      }
    }
  };
  document.addEventListener("visibilitychange", recover);
  window.addEventListener("pageshow", recover);
  window.addEventListener("online", recover);
  connect();
  const fallback = setInterval(() => {
    if (!healthy) emit("sync");
  }, 15000);
  return () => {
    closed = true;
    socket?.close();
    clearTimeout(handshake);
    clearTimeout(retry);
    clearInterval(fallback);
    document.removeEventListener("visibilitychange", recover);
    window.removeEventListener("pageshow", recover);
    window.removeEventListener("online", recover);
  };
}

// Coalesce bursts. A paused view keeps one pending refresh until interaction ends.
export function useLive(
  domains: string,
  refresh: () => void,
  paused = false,
  enabled = true,
) {
  const latest = useRef({ refresh, paused });
  const pending = useRef(false);
  useLayoutEffect(() => {
    latest.current = { refresh, paused };
    if (enabled && !paused && pending.current) {
      pending.current = false;
      refresh();
    }
  });
  useEffect(() => {
    if (!enabled) return;
    let timer = 0;
    const listen: Listener = (domain) => {
      if (domain !== "sync" && !domains.split(" ").includes(domain)) return;
      if (timer) return;
      timer = window.setTimeout(() => {
        timer = 0;
        if (latest.current.paused) pending.current = true;
        else latest.current.refresh();
      }, 150);
    };
    listeners.add(listen);
    stop ??= connectHub();
    return () => {
      clearTimeout(timer);
      pending.current = false;
      listeners.delete(listen);
      if (!listeners.size) {
        stop?.();
        stop = undefined;
      }
    };
  }, [domains, enabled]);
}
