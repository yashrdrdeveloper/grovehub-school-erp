import type {
  SelectAsyncSearchRequest,
  SelectPageInfo,
} from "../../../../../../types/select.props";

export type GetAsyncOptionsRequestKey = (
  searchText: string,
  pageSize: number,
) => string;

export type GetNextAsyncOptionsRequestId = (requestId: number) => number;

export type GetAsyncOptionsFirstPageRequest = (
  searchText: string,
  pageSize: number,
) => SelectAsyncSearchRequest;

export type GetAsyncOptionsNextPageRequest = (
  searchText: string,
  pageInfo: SelectPageInfo,
  pageSize: number,
) => SelectAsyncSearchRequest;
