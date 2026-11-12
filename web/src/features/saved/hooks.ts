import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useMemo } from "react";
import { api } from "../../api/client";

type Problem = { detail?: string };

// Imóveis salvos da organização ativa. Só busca com login.
export function useSaved(loggedIn: boolean) {
  return useQuery({
    queryKey: ["saved"],
    queryFn: async () => {
      const { data, error } = await api.GET("/api/v1/saved");
      if (!data) throw new Error((error as Problem | undefined)?.detail ?? "A API não respondeu");
      return data.items ?? [];
    },
    enabled: loggedIn,
  });
}

export function useSavedIds(loggedIn: boolean): Set<string> {
  const saved = useSaved(loggedIn);
  return useMemo(() => new Set((saved.data ?? []).map((s) => s.listing_id)), [saved.data]);
}

// Salva ou tira dos salvos. A lista é recarregada depois.
export function useToggleSave() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async ({ id, saved }: { id: string; saved: boolean }) => {
      const params = { path: { listing_id: id } };
      const { error, response } = saved
        ? await api.DELETE("/api/v1/saved/{listing_id}", { params })
        : await api.PUT("/api/v1/saved/{listing_id}", { params });
      if (!response.ok) throw new Error((error as Problem | undefined)?.detail ?? "A API não respondeu");
    },
    onSettled: () => qc.invalidateQueries({ queryKey: ["saved"] }),
  });
}
