import type { Meta, StoryObj } from "@storybook/react-vite";
import { Input, INPUT_TYPE } from "../../../../input";
import { FormField } from "../FormField";

const meta = {
  title: "Foundation/Components/FormField",
  component: FormField,
  tags: ["autodocs"],
} satisfies Meta<typeof FormField>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: {
    children: (
      <Input autoComplete="email" name="email" type={INPUT_TYPE.EMAIL} />
    ),
    description: __("Use your work email."),
    label: __("Email address"),
  },
};
