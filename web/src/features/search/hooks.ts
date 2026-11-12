import { keepPreviousData, useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { api } from "../../api/client";
import type { ApiFilters, Sort } from "./params";

async function check<T>(p: Promise<{ data?: T; error?: { detail?: string } }>): Promise<T> {
  const { data, error } = await p;
  if (error || !data) throw new Error(error?.detail ?? "A API não respondeu");
  return data;
}

// Lista com paginação por cursor: cada página pede a próxima com next_cursor.
export function useListings(filters: ApiFilters, sort: Sort, bbox?: string) {
  return useInfiniteQuery({
    queryKey: ["listings", filters, sort, bbox],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) =>
      check(api.GET("/api/v1/listings", { params: { query: { ...filters, sort, bbox, cursor: pageParam, limit: 30 } } })),
    getNextPageParam: (last) => last.next_cursor ?? undefined,
    placeholderData: keepPreviousData,
  });
}

// Pontos do mapa: os mesmos filtros da lista, sem a área do mapa.
export function useMapPoints(filters: ApiFilters) {
  return useQuery({
    queryKey: ["map", filters],
    queryFn: () => check(api.GET("/api/v1/listings/map", { params: { query: filters } })),
    placeholderData: keepPreviousData,
    staleTime: 5 * 60 * 1000,
  });
}

// Sugestões de cidade e bairro, a partir de 2 letras.
export function usePlaces(q: string) {
  const term = q.trim();
  return useQuery({
    queryKey: ["places", term],
    queryFn: () => check(api.GET("/api/v1/places", { params: { query: { q: term } } })),
    enabled: term.length >= 2,
    staleTime: 60 * 1000,
  });
}
