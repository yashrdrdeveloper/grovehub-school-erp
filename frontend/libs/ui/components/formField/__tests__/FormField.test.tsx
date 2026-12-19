// @vitest-environment jsdom
import "@testing-library/jest-dom/vitest";
import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { FormField } from "../FormField";
import { Input } from "../../input/Input";

describe("FormField", () => {
  it("associates the label, description, and validation error with its input", () => {
    render(<FormField label="Email" description="Use your work address." error="Email is required." required><Input type="email" /></FormField>);
    const input = screen.getByLabelText(/Email/u);
    expect(input).toHaveAttribute("aria-invalid", "true");
    expect(input).toHaveAttribute("required");
    expect(input.getAttribute("aria-describedby")).toContain(screen.getByRole("alert").id);
    expect(screen.getByText("Email is required.")).toBeVisible();
  });
});
