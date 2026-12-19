// @vitest-environment jsdom
import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { Breadcrumb } from "../Breadcrumb";

afterEach(cleanup);

describe("Breadcrumb", () => {
  it("renders a named navigation landmark and linked ancestors", () => {
    render(
      <Breadcrumb
        items={[
          { label: "Settings", href: "/settings" },
          { label: "Profile", current: true },
        ]}
        label="Account navigation"
      />,
    );

    expect(screen.getByRole("navigation", { name: "Account navigation" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Settings" })).toHaveAttribute("href", "/settings");
    expect(screen.getByText("Profile")).toHaveAttribute("aria-current", "page");
  });

  it("renders a non-linked item without marking it as the current page", () => {
    render(<Breadcrumb items={[{ label: "Workspace" }]} label="Breadcrumb" />);

    expect(screen.getByText("Workspace")).not.toHaveAttribute("aria-current");
    expect(screen.getByRole("listitem")).toHaveTextContent("Workspace");
  });

  it("renders a separator between items but not before the first item", () => {
    const { container } = render(
      <Breadcrumb
        items={[{ label: "Workspace", href: "/workspace" }, { label: "People", current: true }]}
        label="Breadcrumb"
      />,
    );

    expect(container.querySelectorAll('[data-slot="breadcrumb-separator"]')).toHaveLength(1);
  });
});
