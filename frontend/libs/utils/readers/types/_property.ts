export type PropertyReader<ObjectType, Key extends keyof ObjectType> = (value: ObjectType) => ObjectType[Key];
export type PropertyReaderFactory = <ObjectType, Key extends keyof ObjectType>(key: Key) => PropertyReader<ObjectType, Key>;
