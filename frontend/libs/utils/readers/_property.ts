import type { PropertyReaderFactory } from "./types/_property";

export const _property: PropertyReaderFactory = <ObjectType, Key extends keyof ObjectType>(key: Key) => {
  return (value: ObjectType): ObjectType[Key] => value[key];
};
