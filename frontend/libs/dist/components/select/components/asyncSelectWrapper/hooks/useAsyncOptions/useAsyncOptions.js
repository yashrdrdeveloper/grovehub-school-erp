import { useCallback, useEffect, useRef, useState } from "react";
import _isUndefined from "lodash/isUndefined";
import _noop from "lodash/noop";
import { getAsyncOptionsErrorState, getAsyncOptionsPageErrorState, getAsyncOptionsSuccessState, mergeAsyncOptionsResponse, } from "./helpers/useAsyncOptions.data";
import { getAsyncOptionsFirstPageRequest, getAsyncOptionsNextPageRequest, getAsyncOptionsRequestKey, getNextAsyncOptionsRequestId, } from "./helpers/useAsyncOptions.request";
import { scheduleAsyncOptionsSearch } from "./helpers/useAsyncOptions.schedule";
import { getAsyncOptionsLoadingCompleteState, getAsyncOptionsIsLoading, getAsyncOptionsLoadingState, getCurrentAsyncOptionsState, getPendingAsyncOptionsState, } from "./helpers/useAsyncOptions.loading";
export const useAsyncOptions = (input) => {
    const { enabled, loadOptions, pageSize, searchText } = input;
    const requestKey = getAsyncOptionsRequestKey(searchText, pageSize);
    const [state, setState] = useState(getPendingAsyncOptionsState("", false));
    const requestSequence = useRef(0);
    const currentState = getCurrentAsyncOptionsState(state, requestKey, enabled);
    const loading = getAsyncOptionsIsLoading(currentState, requestKey, enabled);
    const handleOptionSearch = useCallback(async () => {
        if (!enabled) {
            return;
        }
        const requestId = getNextAsyncOptionsRequestId(requestSequence.current);
        requestSequence.current = requestId;
        try {
            const request = getAsyncOptionsFirstPageRequest(searchText, pageSize);
            const response = await loadOptions(request);
            if (requestSequence.current !== requestId)
                return;
            const successState = getAsyncOptionsSuccessState({
                requestKey,
                response,
                loadMore: _noop,
            });
            setState(successState);
        }
        catch {
            if (requestSequence.current !== requestId)
                return;
            const errorState = getAsyncOptionsErrorState({
                requestKey,
                loadMore: _noop,
            });
            setState(errorState);
        }
        finally {
            if (requestSequence.current === requestId) {
                setState((currentOptionsState) => getAsyncOptionsLoadingCompleteState(currentOptionsState, requestKey));
            }
        }
    }, [enabled, loadOptions, pageSize, requestKey, searchText, setState]);
    const cancelOptionSearch = useCallback(() => {
        requestSequence.current += 1;
    }, []);
    const handleOption = useCallback(async () => {
        const { pageInfo } = currentState;
        if (!enabled ||
            _isUndefined(pageInfo) ||
            !pageInfo.hasNext ||
            currentState.loading) {
            return;
        }
        const requestId = getNextAsyncOptionsRequestId(requestSequence.current);
        requestSequence.current = requestId;
        const loadingState = getAsyncOptionsLoadingState(currentState, true);
        setState(loadingState);
        try {
            const request = getAsyncOptionsNextPageRequest(searchText, pageInfo, pageSize);
            const response = await loadOptions(request);
            if (requestSequence.current !== requestId)
                return;
            const nextState = mergeAsyncOptionsResponse({
                currentState,
                response,
                loadMore: _noop,
            });
            setState(nextState);
        }
        catch {
            if (requestSequence.current !== requestId)
                return;
            const errorState = getAsyncOptionsPageErrorState({ currentState });
            setState(errorState);
        }
        finally {
            if (requestSequence.current === requestId) {
                setState((currentOptionsState) => getAsyncOptionsLoadingCompleteState(currentOptionsState, requestKey));
            }
        }
    }, [currentState, enabled, loadOptions, pageSize, requestKey, searchText]);
    useEffect(() => {
        return scheduleAsyncOptionsSearch(handleOptionSearch, cancelOptionSearch);
    }, [cancelOptionSearch, handleOptionSearch]);
    return { ...currentState, loading, loadMore: handleOption };
};
