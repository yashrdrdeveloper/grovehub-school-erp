import type { Meta, StoryObj } from "@storybook/react-vite";
import { Label } from "../Label";
import { Input } from "../../input/Input";

const meta = { title: "Foundation/Components/Label", component: Label, tags: ["autodocs"] } satisfies Meta<typeof Label>;
export default meta;
type Story = StoryObj<typeof meta>;
export const Default: Story = { render: () => <div className="grid w-64 gap-2"><Label htmlFor="label-example">Email address</Label><Input id="label-example" type="email" placeholder="name@example.com" /></div> };
