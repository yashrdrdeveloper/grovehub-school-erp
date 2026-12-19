export type FormatNumericInputValue = (
  value: number | undefined,
  formatValue: (value: number) => string,
) => string;

export type ParseNumericInputValue = (value: string) => number | undefined;
