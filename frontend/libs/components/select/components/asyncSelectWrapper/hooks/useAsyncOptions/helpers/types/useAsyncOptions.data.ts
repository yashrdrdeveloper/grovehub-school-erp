import type { SelectAsyncSearchResponse } from "../../../../../../types/select.props";
import type { AsyncSelectOptionsState } from "../../types/useAsyncOptions.props";

export interface AsyncOptionsRequestResult<TData> {
  requestKey: string;
  response: SelectAsyncSearchResponse<TData>;
  loadMore: () => void;
}

export interface AsyncOptionsPageResult<TData> {
  currentState: AsyncSelectOptionsState<TData>;
  response: SelectAsyncSearchResponse<TData>;
  loadMore: () => void;
}

export type GetAsyncOptionsSuccessState = <TData>(
  input: AsyncOptionsRequestResult<TData>,
) => AsyncSelectOptionsState<TData>;

export type GetAsyncOptionsErrorState = <TData>(
  input: Pick<AsyncOptionsRequestResult<TData>, "requestKey" | "loadMore">,
) => AsyncSelectOptionsState<TData>;

export type MergeAsyncOptionsResponse = <TData>(
  input: AsyncOptionsPageResult<TData>,
) => AsyncSelectOptionsState<TData>;

export interface AsyncOptionsPageErrorInput<TData> {
  currentState: AsyncSelectOptionsState<TData>;
}

export type GetAsyncOptionsPageErrorState = <TData>(
  input: AsyncOptionsPageErrorInput<TData>,
) => AsyncSelectOptionsState<TData>;
