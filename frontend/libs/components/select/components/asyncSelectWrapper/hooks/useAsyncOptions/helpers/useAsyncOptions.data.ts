import _concat from "lodash/concat";
import type {
  GetAsyncOptionsErrorState,
  GetAsyncOptionsPageErrorState,
  GetAsyncOptionsSuccessState,
  MergeAsyncOptionsResponse,
} from "./types/useAsyncOptions.data";

export const getAsyncOptionsSuccessState: GetAsyncOptionsSuccessState = (
  input,
) => {
  const { loadMore, requestKey, response } = input;
  const { items, pageInfo } = response;

  return {
    requestKey,
    items,
    pageInfo,
    loading: false,
    hasError: false,
    hasNext: pageInfo.hasNext,
    loadMore,
  };
};

export const getAsyncOptionsErrorState: GetAsyncOptionsErrorState = (input) => {
  const { loadMore, requestKey } = input;

  return {
    requestKey,
    items: [],
    pageInfo: undefined,
    loading: false,
    hasError: true,
    hasNext: false,
    loadMore,
  };
};

export const getAsyncOptionsPageErrorState: GetAsyncOptionsPageErrorState = (
  input,
) => {
  const { currentState } = input;

  return { ...currentState, loading: false, hasError: true };
};

export const mergeAsyncOptionsResponse: MergeAsyncOptionsResponse = (input) => {
  const { currentState, loadMore, response } = input;
  const { items: currentItems, requestKey } = currentState;
  const { items: nextItems, pageInfo } = response;
  const items = _concat(currentItems, nextItems);

  return {
    ...currentState,
    requestKey,
    items,
    pageInfo,
    loading: false,
    hasError: false,
    hasNext: pageInfo.hasNext,
    loadMore,
  };
};
