// @vitest-environment jsdom
import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { Avatar } from "../Avatar";
import { AVATAR_GRADIENT_ORDER } from "../constants/avatar.gradient";

afterEach(cleanup);

describe("Avatar", () => {
  it("derives initials and accessible name from the person name", () => {
    render(<Avatar firstName="Jasmine" lastName="Dawson" />);

    expect(screen.getByRole("img", { name: "Jasmine Dawson" })).toHaveTextContent("JD");
  });

  it("uses a stable identity gradient for the same person", () => {
    const { container, rerender } = render(<Avatar firstName="Jasmine" lastName="Dawson" />);
    const firstClasses = container.querySelector('[data-slot="avatar-fallback"]')?.className;

    rerender(<Avatar firstName="Jasmine" lastName="Dawson" />);

    expect(container.querySelector('[data-slot="avatar-fallback"]')?.className).toBe(firstClasses);
  });

  it("provides 36 identity gradients", () => {
    expect(AVATAR_GRADIENT_ORDER).toHaveLength(36);
  });

  it("keeps an accessible name-based fallback while the image is unavailable", () => {
    const { container } = render(<Avatar firstName="Jasmine" lastName="Dawson" src="/jasmine-dawson.png" />);

    expect(screen.getByText("JD")).toBeVisible();
    expect(container.querySelector('[data-slot="avatar-fallback"]')).toHaveAttribute("aria-label", "Jasmine Dawson");
  });
});
