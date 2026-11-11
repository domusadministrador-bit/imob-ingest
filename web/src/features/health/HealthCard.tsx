import type { Health } from "../../api/client";

type Props = {
  health?: Health;
  loading: boolean;
  error?: string;
};

const label = { ok: "funcionando", down: "fora do ar" } as const;

// Componente de apresentação: recebe tudo por propriedade e não acessa dados.
export function HealthCard({ health, loading, error }: Props) {
  if (loading) return <p className="text-slate-500">Consultando a API…</p>;
  if (error || !health) return <p className="text-red-700">A API não respondeu: {error}</p>;

  const checkedAt = new Date(health.checked_at).toLocaleString("pt-BR");
  return (
    <dl className="grid grid-cols-[auto_1fr] gap-x-6 gap-y-2 rounded-lg border border-slate-200 p-4">
      <dt className="text-slate-500">Sistema</dt>
      <dd>{label[health.status]}</dd>
      <dt className="text-slate-500">Banco de dados</dt>
      <dd>{label[health.database]}</dd>
      <dt className="text-slate-500">Verificado em</dt>
      <dd>{checkedAt}</dd>
    </dl>
  );
}
