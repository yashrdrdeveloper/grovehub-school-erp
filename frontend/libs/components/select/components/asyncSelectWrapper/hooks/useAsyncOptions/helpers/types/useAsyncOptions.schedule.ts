export type ScheduleAsyncOptionsSearch = (
  handleOptionSearch: () => Promise<void>,
  cancelOptionSearch: () => void,
) => () => void;
