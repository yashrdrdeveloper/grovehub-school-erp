// @vitest-environment jsdom
import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { DIALOG_SIDE, DIALOG_TYPE, Dialog } from "../index";

afterEach(cleanup);

describe("Dialog", () => {
  it("renders its title, description, body, and actions in the mobile sheet layout", () => {
    render(
      <Dialog
        actions={<button type="button">Save</button>}
        description="Review the change before saving."
        onOpenChange={vi.fn()}
        open
        title="Review changes"
      >
        Dialog body
      </Dialog>,
    );

    const dialog = screen.getByRole("dialog", { name: "Review changes" });

    expect(dialog).toHaveClass("w-screen", "bottom-0", "max-w-none");
    expect(screen.getByText("Review the change before saving.")).toBeInTheDocument();
    expect(screen.getByText("Dialog body")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Save" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Close" })).toBeInTheDocument();
  });

  it("renders a side drawer through the Dialog component", () => {
    render(
      <Dialog onOpenChange={vi.fn()} open side={DIALOG_SIDE.RIGHT} title="Account details" type={DIALOG_TYPE.DRAWER}>
        Drawer body
      </Dialog>,
    );

    expect(screen.getByRole("dialog", { name: "Account details" })).toHaveClass("w-screen", "right-0", "h-dvh");
  });

  it("allows the close button accessible label to be customized", () => {
    render(<Dialog closeLabel="Dismiss dialog" onOpenChange={vi.fn()} open title="Review changes">Dialog body</Dialog>);

    expect(screen.getByRole("button", { name: "Dismiss dialog" })).toBeInTheDocument();
  });
});
