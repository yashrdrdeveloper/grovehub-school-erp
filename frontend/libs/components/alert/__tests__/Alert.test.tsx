// @vitest-environment jsdom
import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { Alert } from "../Alert";

afterEach(cleanup);

describe("Alert", () => {
  it("uses status semantics for informational content", () => {
    render(<Alert description="The record was saved." title="Saved" />);
    expect(screen.getByRole("status")).toBeVisible();
  });

  it("uses alert semantics for destructive content and renders action", () => {
    render(<Alert action={<button type="button">Retry</button>} description="Check the form." title="Unable to save" variant="destructive" />);
    expect(screen.getByRole("alert")).toBeVisible();
    expect(screen.getByRole("button", { name: "Retry" })).toBeVisible();
  });

  it("renders description without an empty title", () => {
    render(<Alert description="A quiet update." />);
    expect(screen.getByRole("status")).toHaveTextContent("A quiet update.");
    expect(document.querySelector('[data-slot="alert-title"]')).toBeNull();
  });
});
