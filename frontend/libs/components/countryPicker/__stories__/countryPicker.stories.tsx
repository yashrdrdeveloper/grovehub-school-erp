import type { Meta, StoryObj } from "@storybook/react-vite";
import { CountryPicker } from "../index";

const meta = {
  title: "Foundation/Components/Country Picker",
  component: CountryPicker,
  args: {
    label: "Country calling code",
    options: [
      { label: "United States (+1)", value: "+1" },
      { label: "United Kingdom (+44)", value: "+44" },
      { label: "India (+91)", value: "+91" },
    ],
    value: "+91",
    onValueChange: () => undefined,
  },
  tags: ["autodocs"],
} satisfies Meta<typeof CountryPicker>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
