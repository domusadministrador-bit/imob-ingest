import { Link } from "@tanstack/react-router";
import { Heart, Map as MapIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { useMe } from "../account/hooks";
import { AppBar } from "../shell/AppBar";
import { useSaved, useToggleSave } from "./hooks";
import { SavedCard } from "./SavedCard";

// Imóveis salvos da organização ativa.
export function SavedPage() {
  const me = useMe();
  const saved = useSaved(!!me.data);
  const toggle = useToggleSave();
  const items = saved.data ?? [];

  return (
    <div className="flex min-h-dvh flex-col bg-muted/40">
      <AppBar />
      <main className="mx-auto w-full max-w-5xl px-4 py-6">
        <div className="mb-5">
          <h1 className="text-xl font-semibold">Imóveis salvos</h1>
          <p className="text-sm text-muted-foreground">
            Preço e situação atualizados a cada lista da Caixa.
          </p>
        </div>

        {me.isPending || (me.data && saved.isPending) ? (
          <div className="grid gap-4 md:grid-cols-2">{[0, 1].map((i) => <Skeleton key={i} className="h-60 rounded-xl" />)}</div>
        ) : !me.data ? (
          <Empty icon={<Heart />} title="Entre para salvar imóveis"
            text="Com uma conta, você guarda imóveis e acompanha o preço e a situação de cada um na lista da Caixa."
            action={<Button asChild><Link to="/entrar" search={{ volta: "/salvos" }}>Entrar</Link></Button>} />
        ) : saved.error ? (
          <p className="rounded-lg border border-destructive/30 bg-destructive/5 p-4 text-sm text-destructive">
            Não foi possível carregar os salvos: {saved.error.message}
          </p>
        ) : items.length === 0 ? (
          <Empty icon={<Heart />} title="Nenhum imóvel salvo ainda"
            text="Toque no coração de um imóvel no mapa ou na lista para guardá-lo aqui."
            action={<Button asChild variant="outline"><Link to="/"><MapIcon />Ir para o mapa</Link></Button>} />
        ) : (
          <div className="grid gap-4 md:grid-cols-2">
            {items.map((item) => (
              <SavedCard key={item.listing_id} item={item}
                removing={toggle.isPending && toggle.variables?.id === item.listing_id}
                onRemove={() => toggle.mutate({ id: item.listing_id, saved: true })} />
            ))}
          </div>
        )}
      </main>
    </div>
  );
}

function Empty({ icon, title, text, action }: { icon: React.ReactNode; title: string; text: string; action: React.ReactNode }) {
  return (
    <div className="flex flex-col items-center gap-3 rounded-xl border border-dashed bg-background px-6 py-16 text-center">
      <span className="text-muted-foreground [&_svg]:size-8">{icon}</span>
      <p className="font-medium">{title}</p>
      <p className="max-w-sm text-sm text-muted-foreground">{text}</p>
      {action}
    </div>
  );
}
