export type LoadingResult = readonly [isLoading: boolean, setLoading: () => void, setLoaded: () => void];
export type UseLoading = (initialLoading?: boolean) => LoadingResult;
