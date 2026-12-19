import _noop from "lodash/noop";
import type {
  GetAsyncOptionsCurrentState,
  GetAsyncOptionsIsLoading,
  GetAsyncOptionsLoadingCompleteState,
  GetAsyncOptionsLoadingState,
  GetPendingAsyncOptionsState,
} from "./types/useAsyncOptions.loading";

export const getPendingAsyncOptionsState: GetPendingAsyncOptionsState = (
  requestKey,
  loading,
) => ({
  requestKey,
  items: [],
  pageInfo: undefined,
  loading,
  hasError: false,
  hasNext: false,
  loadMore: _noop,
});

export const getCurrentAsyncOptionsState: GetAsyncOptionsCurrentState = (
  state,
  requestKey,
  enabled,
) => {
  if (state.requestKey === requestKey) {
    return state;
  }

  return getPendingAsyncOptionsState(requestKey, enabled);
};

export const getAsyncOptionsLoadingState: GetAsyncOptionsLoadingState = (
  state,
  loading,
) => {
  return { ...state, loading };
};

export const getAsyncOptionsIsLoading: GetAsyncOptionsIsLoading = (
  state,
  requestKey,
  enabled,
) => {
  const hasPendingRequest = enabled && state.requestKey !== requestKey;
  return state.loading || hasPendingRequest;
};

export const getAsyncOptionsLoadingCompleteState: GetAsyncOptionsLoadingCompleteState =
  (state, requestKey) => {
    if (state.requestKey !== requestKey) {
      return state;
    }

    return getAsyncOptionsLoadingState(state, false);
  };
