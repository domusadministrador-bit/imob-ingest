import { Link, useLocation, useNavigate } from "@tanstack/react-router";
import { Heart, LogOut } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuSeparator, DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { useLogout, useMe } from "./hooks";

// Canto direito da barra: "Entrar" sem login; com login, o menu da conta.
export function AccountMenu() {
  const me = useMe();
  const logout = useLogout();
  const navigate = useNavigate();
  const here = useLocation({ select: (l) => l.href });

  if (me.isPending) return <div className="size-9" />;
  if (!me.data) {
    return (
      <Button asChild size="sm">
        <Link to="/entrar" search={here.startsWith("/entrar") ? {} : { volta: here }}>Entrar</Link>
      </Button>
    );
  }
  const initial = me.data.email.charAt(0).toUpperCase();
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="ghost" size="icon" className="rounded-full" aria-label="Conta">
          <span className="flex size-8 items-center justify-center rounded-full bg-primary text-sm font-semibold text-primary-foreground">
            {initial}
          </span>
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-60">
        <DropdownMenuLabel className="font-normal">
          <p className="truncate text-sm font-medium">{me.data.email}</p>
          <p className="text-xs text-muted-foreground">{me.data.org_name}</p>
        </DropdownMenuLabel>
        <DropdownMenuSeparator />
        <DropdownMenuItem asChild>
          <Link to="/salvos"><Heart />Imóveis salvos</Link>
        </DropdownMenuItem>
        <DropdownMenuItem onSelect={() => logout.mutate(undefined, { onSuccess: () => navigate({ to: "/" }) })}>
          <LogOut />Sair
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
