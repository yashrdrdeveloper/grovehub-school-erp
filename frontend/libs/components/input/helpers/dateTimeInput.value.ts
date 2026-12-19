import _isUndefined from "lodash/isUndefined";

export const getDateTimeInputDisplayValue = (
  timestamp: number | undefined,
): string => {
  if (_isUndefined(timestamp)) {
    return "";
  }

  const date = new Date(timestamp);
  const year = date.getFullYear();
  const month = `${date.getMonth() + 1}`.padStart(2, "0");
  const day = `${date.getDate()}`.padStart(2, "0");
  const hours = `${date.getHours()}`.padStart(2, "0");
  const minutes = `${date.getMinutes()}`.padStart(2, "0");

  return `${year}-${month}-${day}T${hours}:${minutes}`;
};

export const getDateTimeInputTimestamp = (
  value: string,
): number | undefined => {
  if (value.length === 0) {
    return undefined;
  }

  const timestamp = new Date(value).getTime();

  if (Number.isNaN(timestamp)) {
    return undefined;
  }

  return timestamp;
};
