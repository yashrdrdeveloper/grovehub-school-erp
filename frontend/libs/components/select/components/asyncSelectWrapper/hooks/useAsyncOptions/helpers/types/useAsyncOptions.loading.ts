import type { AsyncSelectOptionsState } from "../../types/useAsyncOptions.props";

export type GetPendingAsyncOptionsState = <TData>(
  requestKey: string,
  loading: boolean,
) => AsyncSelectOptionsState<TData>;

export type GetAsyncOptionsCurrentState = <TData>(
  state: AsyncSelectOptionsState<TData>,
  requestKey: string,
  enabled: boolean,
) => AsyncSelectOptionsState<TData>;

export type GetAsyncOptionsLoadingState = <TData>(
  state: AsyncSelectOptionsState<TData>,
  loading: boolean,
) => AsyncSelectOptionsState<TData>;

export type GetAsyncOptionsIsLoading = <TData>(
  state: AsyncSelectOptionsState<TData>,
  requestKey: string,
  enabled: boolean,
) => boolean;

export type GetAsyncOptionsLoadingCompleteState = <TData>(
  state: AsyncSelectOptionsState<TData>,
  requestKey: string,
) => AsyncSelectOptionsState<TData>;
