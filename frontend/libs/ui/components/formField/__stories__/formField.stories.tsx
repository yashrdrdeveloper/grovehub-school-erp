import type { Meta, StoryObj } from "@storybook/react-vite";
import { FormField } from "../FormField";
import { Input } from "../../input/Input";

const meta = {
  title: "Foundation/Components/FormField",
  component: FormField,
  tags: ["autodocs"],
} satisfies Meta<typeof FormField>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = { args: {
    label: "Email address",
    children: <Input aria-label="Email address" type="email" placeholder="name@example.com" />,
    description: "Use your work email.",
  } };
