import { useMutation as useTanStackMutation, useQueryClient } from "@tanstack/react-query";
import { invalidateMutationQueries } from "./helpers/useMutation.invalidateQueries";
import type { UseMutation } from "./types/useMutation";

export const useMutation: UseMutation = (options) => {
  const queryClient = useQueryClient();
  return useTanStackMutation({
    mutationFn: options.mutation,
    onSuccess: async () => {
      await invalidateMutationQueries(queryClient, options.invalidate ?? []);
    },
  });
};
