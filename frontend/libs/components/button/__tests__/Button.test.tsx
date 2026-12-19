// @vitest-environment jsdom
import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { BUTTON_VARIANT, Button } from "../index";
import { CONTROL_SIZE } from "../../constants/controlSize";

afterEach(cleanup);

describe("Button", () => {
  it("uses the shared control size and public primary variant by default", () => {
    render(<Button>Continue</Button>);

    const button = screen.getByRole("button", { name: "Continue" });

    expect(button).toHaveAttribute("data-size", CONTROL_SIZE.MD);
    expect(button).toHaveAttribute("data-variant", "default");
  });

  it("preserves disabled and loading behavior", () => {
    render(<Button loading>Saving</Button>);

    const button = screen.getByRole("button", { name: "Saving" });

    expect(button).toBeDisabled();
    expect(button).toHaveAttribute("aria-busy", "true");
    expect(button.querySelector("svg")).toBeInTheDocument();
  });

  it("maps public variants to the base button variants", () => {
    render(<Button variant={BUTTON_VARIANT.DESTRUCTIVE}>Remove access</Button>);

    expect(
      screen.getByRole("button", { name: "Remove access" }),
    ).toHaveAttribute("data-variant", "destructive");
  });
});
