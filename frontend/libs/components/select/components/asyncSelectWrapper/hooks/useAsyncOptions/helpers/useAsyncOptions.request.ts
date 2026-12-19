import _defaultTo from "lodash/defaultTo";
import type { SelectAsyncSearchRequest } from "../../../../../types/select.props";
import type {
  GetAsyncOptionsFirstPageRequest,
  GetAsyncOptionsNextPageRequest,
  GetAsyncOptionsRequestKey,
  GetNextAsyncOptionsRequestId,
} from "./types/useAsyncOptions.request";

export const getAsyncOptionsRequestKey: GetAsyncOptionsRequestKey = (
  searchText,
  pageSize,
) => {
  return `${searchText}:${pageSize}`;
};

export const getNextAsyncOptionsRequestId: GetNextAsyncOptionsRequestId = (
  requestId,
) => requestId + 1;

export const getAsyncOptionsFirstPageRequest: GetAsyncOptionsFirstPageRequest =
  (searchText, pageSize) => {
    const request: SelectAsyncSearchRequest = {
      searchText,
      pageInfo: { pageNumber: 1, rowSize: pageSize },
    };

    return request;
  };

export const getAsyncOptionsNextPageRequest: GetAsyncOptionsNextPageRequest = (
  searchText,
  pageInfo,
  pageSize,
) => {
  return {
    searchText,
    pageInfo: {
      pageNumber: _defaultTo(pageInfo.pageNumber, 1) + 1,
      rowSize: _defaultTo(pageInfo.rowSize, pageSize),
      cursor: _defaultTo(pageInfo.nextCursor, ""),
    },
  };
};
