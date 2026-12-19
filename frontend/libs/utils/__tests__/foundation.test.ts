import { describe, expect, it } from "vitest";
import { isEmpty } from "../predicates/isEmpty";
import { isEqual } from "../predicates/isEqual";
import { uniqueBy } from "../collections/uniqueBy";
import { getFormattedDate } from "../localization/getFormattedDate";
import { interpolate } from "../../providers/localizationProvider/hooks/useInternationalization/helpers/useInternationalization.interpolate";

describe("shared utility contracts", () => {
  it("uses explicit emptiness semantics", () => {
    expect(isEmpty(null)).toBe(true);
    expect(isEmpty(" ")).toBe(false);
    expect(isEmpty(0)).toBe(false);
    expect(isEmpty(new Map())).toBe(true);
    expect(isEmpty({ value: undefined })).toBe(false);
  });

  it("uses Object.is equality", () => {
    expect(isEqual(Number.NaN, Number.NaN)).toBe(true);
    expect(isEqual(0, -0)).toBe(false);
  });

  it("keeps the first item for a duplicate key", () => {
    expect(uniqueBy([{ id: 1, value: "first" }, { id: 1, value: "second" }, { id: 2, value: "other" }], (item) => item.id)).toEqual([{ id: 1, value: "first" }, { id: 2, value: "other" }]);
  });

  it("formats a date-only value consistently in UTC", () => {
    expect(getFormattedDate("2026-12-25", { locale: "en-GB" })).toBe("25 Dec 2026");
  });

  it("interpolates named values and rejects missing or unused values", () => {
    expect(interpolate("Hello {{name}}", { name: "Sam" })).toBe("Hello Sam");
    expect(() => interpolate("Hello {{name}}", {})).toThrow("Missing translation value");
    expect(() => interpolate("Hello", { name: "Sam" })).toThrow("Unused translation value");
  });
});
