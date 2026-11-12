import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, type Me } from "../../api/client";

type Problem = { detail?: string };
const fail = (error: unknown): never => {
  throw new Error((error as Problem | undefined)?.detail ?? "A API não respondeu");
};

// Quem está logado; null sem login.
export function useMe() {
  return useQuery({
    queryKey: ["me"],
    queryFn: async (): Promise<Me | null> => {
      const { data, error, response } = await api.GET("/api/v1/me");
      if (response.status === 401) return null;
      return data ?? fail(error);
    },
    staleTime: 5 * 60 * 1000,
    retry: false,
  });
}

export function useRequestCode() {
  return useMutation({
    mutationFn: async (email: string) => {
      const { error, response } = await api.POST("/api/v1/auth/code/request", { body: { email } });
      if (!response.ok) fail(error);
    },
  });
}

export function useVerifyCode() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (input: { email: string; code: string }) => {
      const { data, error } = await api.POST("/api/v1/auth/code/verify", { body: input });
      return data ?? fail(error);
    },
    onSuccess: (me) => {
      qc.setQueryData(["me"], me);
      qc.invalidateQueries({ queryKey: ["saved"] });
    },
  });
}

export function useLogout() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async () => {
      await api.POST("/api/v1/auth/logout");
    },
    onSuccess: () => {
      qc.setQueryData(["me"], null);
      qc.removeQueries({ queryKey: ["saved"] });
    },
  });
}
