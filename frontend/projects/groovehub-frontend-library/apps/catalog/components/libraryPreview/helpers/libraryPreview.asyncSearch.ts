import type { SelectAsyncSearch } from "@groovehub/frontend-libs/components/select";
import { PLAYGROUND_USERS_API_URL } from "../../../constants/libraryPreview.api";
import type {
  PlaygroundUser,
  PlaygroundUserSearchResponse,
} from "../../../types/libraryPreview.user";

export const loadPlaygroundUsers: SelectAsyncSearch<PlaygroundUser> = async (
  request,
) => {
  const { pageInfo, searchText } = request;
  const skip = (pageInfo.pageNumber - 1) * pageInfo.rowSize;
  const url = getPlaygroundUsersUrl(searchText, pageInfo.rowSize, skip);
  const response = await fetch(url);

  if (!response.ok) {
    throw new Error("User search is currently unavailable.");
  }

  const result = (await response.json()) as PlaygroundUserSearchResponse;
  const nextSkip = result.skip + result.users.length;

  return {
    items: result.users,
    pageInfo: {
      pageNumber: pageInfo.pageNumber,
      rowSize: pageInfo.rowSize,
      totalRecords: result.total,
      hasNext: nextSkip < result.total,
    },
  };
};

const getPlaygroundUsersUrl = (
  searchText: string,
  limit: number,
  skip: number,
): string => {
  const query = new URLSearchParams({
    q: searchText,
    limit: String(limit),
    skip: String(skip),
  });
  return `${PLAYGROUND_USERS_API_URL}?${query.toString()}`;
};
