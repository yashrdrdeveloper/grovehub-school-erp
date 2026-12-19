// @vitest-environment jsdom
import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { CARD_DENSITY, CARD_TYPE, Card } from "../index";

afterEach(cleanup);

describe("Card", () => {
  it("renders the structured card fields through Card props", () => {
    const { container } = render(
      <Card
        type={CARD_TYPE.STRUCTURED}
        header="Account"
        title="Profile"
        description="Personal details"
        action="Edit"
        content="Account details"
        footer="Updated today"
      />,
    );

    expect(screen.getByText("Profile")).toHaveAttribute("data-slot", "card-title");
    expect(screen.getByText("Account details")).toHaveAttribute("data-slot", "card-content");
    expect(container.querySelector('[data-slot="card-header"]')).toHaveTextContent("Account");
    expect(screen.getByText("Personal details")).toHaveAttribute("data-slot", "card-description");
    expect(screen.getByText("Edit")).toHaveAttribute("data-slot", "card-action");
    expect(screen.getByText("Updated today")).toHaveAttribute("data-slot", "card-footer");
  });

  it("renders arbitrary children when the card type is custom", () => {
    render(<Card type={CARD_TYPE.CUSTOM}><strong>Custom composition</strong></Card>);

    expect(screen.getByText("Custom composition")).toBeInTheDocument();
  });

  it("applies compact density to the card root", () => {
    const { container } = render(<Card density={CARD_DENSITY.COMPACT}>Compact content</Card>);

    expect(container.firstElementChild).toHaveClass("[--card-spacing:--spacing(3)]");
    expect(container.firstElementChild).toHaveAttribute("data-slot", "card");
  });
});
