import _noop from "lodash/noop";
export const getPendingAsyncOptionsState = (requestKey, loading) => ({
    requestKey,
    items: [],
    pageInfo: undefined,
    loading,
    hasError: false,
    hasNext: false,
    loadMore: _noop,
});
export const getCurrentAsyncOptionsState = (state, requestKey, enabled) => {
    if (state.requestKey === requestKey) {
        return state;
    }
    return getPendingAsyncOptionsState(requestKey, enabled);
};
export const getAsyncOptionsLoadingState = (state, loading) => {
    return { ...state, loading };
};
export const getAsyncOptionsIsLoading = (state, requestKey, enabled) => {
    const hasPendingRequest = enabled && state.requestKey !== requestKey;
    return state.loading || hasPendingRequest;
};
export const getAsyncOptionsLoadingCompleteState = (state, requestKey) => {
    if (state.requestKey !== requestKey) {
        return state;
    }
    return getAsyncOptionsLoadingState(state, false);
};
