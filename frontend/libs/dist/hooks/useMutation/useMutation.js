import { useMutation as useTanStackMutation, useQueryClient } from "@tanstack/react-query";
import map from "lodash/map";
export const useMutation = (options) => {
    const queryClient = useQueryClient();
    return useTanStackMutation({
        mutationFn: options.mutation,
        onSuccess: async () => {
            await Promise.all(map(options.invalidate ?? [], (key) => queryClient.invalidateQueries({ queryKey: key })));
        },
    });
};
