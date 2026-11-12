import { Heart } from "lucide-react";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

type Props = {
  saved: boolean;
  pending?: boolean;
  onToggle: () => void;
  className?: string;
};

// Coração de salvar. Componente de apresentação.
export function SaveButton({ saved, pending, onToggle, className }: Props) {
  return (
    <Button
      variant="ghost" size="icon-sm" aria-pressed={saved} disabled={pending}
      aria-label={saved ? "Tirar dos salvos" : "Salvar imóvel"} title={saved ? "Tirar dos salvos" : "Salvar imóvel"}
      onClick={(e) => { e.stopPropagation(); onToggle(); }}
      className={cn("rounded-full text-muted-foreground hover:text-rose-600", saved && "text-rose-600", className)}
    >
      <Heart className={cn(saved && "fill-current")} />
    </Button>
  );
}
