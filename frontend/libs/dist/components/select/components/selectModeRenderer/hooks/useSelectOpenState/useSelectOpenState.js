import { useState } from "react";
export const useSelectOpenState = (notifyOpenChange) => {
    const [open, setOpen] = useState(false);
    const onOpenChange = (nextOpen) => {
        setOpen(nextOpen);
        notifyOpenChange?.(nextOpen);
    };
    return { open, onOpenChange };
};
