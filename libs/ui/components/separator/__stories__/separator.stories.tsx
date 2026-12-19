import type { Meta, StoryObj } from "@storybook/react-vite";
import { Separator } from "../Separator";

const meta = { title: "Foundation/Components/Separator", component: Separator, tags: ["autodocs"] } satisfies Meta<typeof Separator>;
export default meta;
type Story = StoryObj<typeof meta>;
export const Default: Story = { render: () => <div className="w-64 space-y-3"><span>First item</span><Separator /><span>Second item</span></div> };
export const Vertical: Story = { render: () => <div className="flex h-8 items-center gap-3"><span>First item</span><Separator orientation="vertical" /><span>Second item</span></div> };
