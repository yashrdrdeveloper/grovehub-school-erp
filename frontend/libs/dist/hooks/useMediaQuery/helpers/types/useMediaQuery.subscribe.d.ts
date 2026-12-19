export type SubscribeToMediaQuery = (query: string, listener: () => void) => () => void;
