import _map from "lodash/map";
export const invalidateMutationQueries = async (queryClient, queryKeys) => {
    await Promise.all(_map(queryKeys, (queryKey) => queryClient.invalidateQueries({ queryKey })));
};
