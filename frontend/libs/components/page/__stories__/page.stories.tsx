import type { Meta, StoryObj } from "@storybook/react-vite";
import { Button } from "../../button";
import { Page } from "../Page";

const meta = {
  title: "Foundation/Components/Page",
  component: Page,
  parameters: { layout: "fullscreen" },
  tags: ["autodocs"],
} satisfies Meta<typeof Page>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  render: () => (
    <Page>
      <Page.Header
        actions={<Button>New item</Button>}
        description="Review and manage the information in this section."
        title="Page title"
      />
      <Page.Body className="py-6">Page content</Page.Body>
      <Page.Footer className="border-t border-border pt-4">Page actions</Page.Footer>
    </Page>
  ),
};
