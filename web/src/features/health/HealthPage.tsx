import { HealthCard } from "./HealthCard";
import { useHealth } from "./useHealth";

export function HealthPage() {
  const { data, isPending, error } = useHealth();
  return (
    <main className="mx-auto max-w-xl p-6">
      <h1 className="mb-4 text-2xl font-semibold">Imob</h1>
      <HealthCard health={data} loading={isPending} error={error?.message} />
    </main>
  );
}
