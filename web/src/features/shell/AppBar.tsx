import { Link } from "@tanstack/react-router";
import { Heart, Map as MapIcon, MapPinHouse } from "lucide-react";
import type { ReactNode } from "react";
import { cn } from "@/lib/utils";
import { AccountMenu } from "../account/AccountMenu";

type Props = {
  center?: ReactNode; // campo de busca da página, quando houver
};

const navItem = "inline-flex h-9 items-center gap-2 rounded-lg px-3 text-sm font-medium text-muted-foreground transition-colors hover:bg-muted hover:text-foreground";

// Barra do topo, igual em todas as páginas: marca, menu, busca da página e conta.
export function AppBar({ center }: Props) {
  return (
    <header className="flex flex-col gap-2 border-b bg-background px-3 py-2 sm:flex-row sm:items-center sm:gap-4 sm:px-4">
      <div className="flex items-center gap-1 sm:contents">
        <Link to="/" className="mr-2 flex shrink-0 items-center gap-1.5 text-lg font-semibold tracking-tight">
          <MapPinHouse className="size-5 text-primary" aria-hidden />
          Imob
        </Link>
        <nav className="flex items-center gap-1" aria-label="Menu">
          <Link to="/" className={navItem} activeOptions={{ exact: true, includeSearch: false }}
            activeProps={{ className: cn(navItem, "bg-muted text-foreground") }}>
            <MapIcon className="size-4" aria-hidden />
            Mapa
          </Link>
          <Link to="/salvos" className={navItem} activeProps={{ className: cn(navItem, "bg-muted text-foreground") }}>
            <Heart className="size-4" aria-hidden />
            Salvos
          </Link>
        </nav>
        <div className={cn("ml-auto", center && "sm:order-last sm:ml-0")}><AccountMenu /></div>
      </div>
      {center && <div className="min-w-0 sm:mx-auto sm:w-full sm:max-w-lg">{center}</div>}
    </header>
  );
}
