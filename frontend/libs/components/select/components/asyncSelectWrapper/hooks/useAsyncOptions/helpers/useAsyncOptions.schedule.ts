import type { ScheduleAsyncOptionsSearch } from "./types/useAsyncOptions.schedule";

export const scheduleAsyncOptionsSearch: ScheduleAsyncOptionsSearch = (
  handleOptionSearch,
  cancelOptionSearch,
) => {
  const timeoutId = globalThis.setTimeout(() => {
    void handleOptionSearch();
  }, 0);

  return (): void => {
    globalThis.clearTimeout(timeoutId);
    cancelOptionSearch();
  };
};
