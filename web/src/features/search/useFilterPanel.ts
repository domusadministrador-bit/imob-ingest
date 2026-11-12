import { useEffect, useState } from "react";

const WIDE = "(min-width: 1280px)";
const KEY = "imob.filtros-abertos";

// Onde os filtros aparecem: nas telas largas, numa coluna fixa à direita do mapa, que pode
// ser recolhida (a escolha fica guardada neste navegador); nas outras, numa gaveta.
export function useFilterPanel() {
  const [wide, setWide] = useState(() => window.matchMedia(WIDE).matches);
  const [docked, setDocked] = useState(() => read() ?? true);
  const [sheetOpen, setSheetOpen] = useState(false);

  useEffect(() => {
    const mq = window.matchMedia(WIDE);
    const onChange = () => setWide(mq.matches);
    mq.addEventListener("change", onChange);
    return () => mq.removeEventListener("change", onChange);
  }, []);

  const toggle = () => {
    if (!wide) return setSheetOpen((o) => !o);
    setDocked((d) => {
      write(!d);
      return !d;
    });
  };

  return { docked: wide && docked, open: wide ? docked : sheetOpen, sheetOpen: !wide && sheetOpen, setSheetOpen, toggle };
}

function read(): boolean | undefined {
  try {
    const v = localStorage.getItem(KEY);
    return v === null ? undefined : v === "1";
  } catch {
    return undefined;
  }
}

function write(open: boolean) {
  try {
    localStorage.setItem(KEY, open ? "1" : "0");
  } catch {
    // sem armazenamento (aba anônima): a escolha vale só nesta visita
  }
}
