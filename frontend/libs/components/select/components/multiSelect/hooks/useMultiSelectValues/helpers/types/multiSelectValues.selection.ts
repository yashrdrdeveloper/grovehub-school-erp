export type IsMultiSelectValueSelected = <TValue>(
  values: readonly TValue[],
  value: TValue,
) => boolean;

export type GetMultiSelectNextValues = <TValue>(
  values: readonly TValue[],
  value: TValue,
  selected: boolean,
) => readonly TValue[];

export type RemoveMultiSelectValue = <TValue>(
  values: readonly TValue[],
  value: TValue,
) => readonly TValue[];
