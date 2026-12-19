// @vitest-environment jsdom
import { act, fireEvent, renderHook } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { useControllableState } from "../useControllableState/useControllableState";
import { useDebounce } from "../useDebounce/useDebounce";
import { useInputModality } from "../useInputModality/useInputModality";
import { useLoading } from "../useLoading/useLoading";
import { useVisibility } from "../useVisibility/useVisibility";

afterEach(() => vi.useRealTimers());

describe("foundation hooks", () => {
  it("shows and hides visibility with stable tuple actions", () => {
    const { result } = renderHook(() => useVisibility());
    expect(result.current[0]).toBe(false);
    act(() => result.current[1]());
    expect(result.current[0]).toBe(true);
    act(() => result.current[2]());
    expect(result.current[0]).toBe(false);
  });

  it("tracks loading state with a readonly tuple API", () => {
    const { result } = renderHook(() => useLoading());
    act(() => result.current[1]());
    expect(result.current[0]).toBe(true);
    act(() => result.current[2]());
    expect(result.current[0]).toBe(false);
  });

  it("debounces the latest value", () => {
    vi.useFakeTimers();
    const { result, rerender } = renderHook(({ value }) => useDebounce(value, 100), { initialProps: { value: "first" } });
    rerender({ value: "last" });
    expect(result.current).toBe("first");
    act(() => vi.advanceTimersByTime(100));
    expect(result.current).toBe("last");
  });

  it("tracks keyboard and pointer input modalities", () => {
    const { result } = renderHook(() => useInputModality());
    act(() => fireEvent.keyDown(window, { key: "Tab" }));
    expect(result.current).toBe("keyboard");
    act(() => fireEvent.pointerDown(window));
    expect(result.current).toBe("pointer");
  });

  it("supports controlled and uncontrolled state", () => {
    const onChange = vi.fn();
    const { result, rerender } = renderHook(({ value }) => useControllableState({ value, defaultValue: "draft", onChange }), { initialProps: { value: undefined as string | undefined } });
    act(() => result.current[1]("local"));
    expect(result.current[0]).toBe("local");
    rerender({ value: "parent" });
    act(() => result.current[1]("next"));
    expect(result.current[0]).toBe("parent");
    expect(onChange).toHaveBeenCalledWith("next");
  });
});
