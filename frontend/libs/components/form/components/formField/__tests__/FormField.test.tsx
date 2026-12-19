// @vitest-environment jsdom
import "@testing-library/jest-dom/vitest";
import { render, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { Input, INPUT_TYPE } from "../../../../input";
import { FormField } from "../FormField";

describe("FormField", () => {
  it("associates a required label and validation error with its input", () => {
    const { container } = render(
      <FormField error="Email is required." label="Email" required>
        <Input type={INPUT_TYPE.EMAIL} />
      </FormField>,
    );

    const input = within(container).getByLabelText(/Email/u);
    const error = within(container).getByRole("alert");

    expect(input).toHaveAttribute("aria-invalid", "true");
    expect(input).toHaveAttribute("required");
    expect(input.getAttribute("aria-describedby")).toContain(error.id);
    expect(error).toHaveTextContent("Email is required.");
  });

  it("associates the description with its input when there is no error", () => {
    const { container } = render(
      <FormField description="Use your work email." label="Email">
        <Input type={INPUT_TYPE.EMAIL} />
      </FormField>,
    );

    const input = within(container).getByLabelText(/Email/u);
    const description = within(container).getByText("Use your work email.");

    expect(input.getAttribute("aria-describedby")).toContain(description.id);
  });
});
