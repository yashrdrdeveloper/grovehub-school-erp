import _defaultTo from "lodash/defaultTo";
export const getAsyncOptionsRequestKey = (searchText, pageSize) => {
    return `${searchText}:${pageSize}`;
};
export const getNextAsyncOptionsRequestId = (requestId) => requestId + 1;
export const getAsyncOptionsFirstPageRequest = (searchText, pageSize) => {
    const request = {
        searchText,
        pageInfo: { pageNumber: 1, rowSize: pageSize },
    };
    return request;
};
export const getAsyncOptionsNextPageRequest = (searchText, pageInfo, pageSize) => {
    return {
        searchText,
        pageInfo: {
            pageNumber: _defaultTo(pageInfo.pageNumber, 1) + 1,
            rowSize: _defaultTo(pageInfo.rowSize, pageSize),
            cursor: _defaultTo(pageInfo.nextCursor, ""),
        },
    };
};
