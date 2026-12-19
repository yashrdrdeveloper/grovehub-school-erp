// @vitest-environment jsdom
import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { TEXT_AS, TEXT_SIZE, Text } from "../index";

afterEach(cleanup);

describe("Text", () => {
  it("renders semantic heading levels with their responsive heading styles", () => {
    const { rerender } = render(<Text as={TEXT_AS.H1}>Page title</Text>);

    expect(screen.getByRole("heading", { level: 1, name: "Page title" })).toHaveClass("font-semibold");

    rerender(<Text as={TEXT_AS.H6}>Small heading</Text>);

    expect(screen.getByRole("heading", { level: 6, name: "Small heading" })).toHaveClass("font-semibold");
  });

  it("keeps paragraph and inline text size variants", () => {
    const { rerender } = render(<Text size={TEXT_SIZE.SMALL}>Supporting text</Text>);

    expect(screen.getByText("Supporting text").tagName).toBe("P");

    rerender(<Text as={TEXT_AS.SPAN} size={TEXT_SIZE.LARGE}>Inline text</Text>);

    expect(screen.getByText("Inline text").tagName).toBe("SPAN");
  });

  it("renders a label element with its control association", () => {
    render(<Text as={TEXT_AS.LABEL} htmlFor="email-address">Email address</Text>);

    expect(screen.getByText("Email address").tagName).toBe("LABEL");
    expect(screen.getByText("Email address")).toHaveAttribute("for", "email-address");
  });
});
