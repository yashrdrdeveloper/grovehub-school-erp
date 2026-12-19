import type { Meta, StoryObj } from "@storybook/react-vite";
import { Code } from "..";

const meta = {
  title: "Foundation/Code",
  component: Code,
  args: { children: "<Button variant={BUTTON_VARIANT.PRIMARY}>Create user</Button>" },
} satisfies Meta<typeof Code>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
