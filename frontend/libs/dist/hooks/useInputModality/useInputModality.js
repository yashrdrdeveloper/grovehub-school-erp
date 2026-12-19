import { useEffect, useState } from "react";
export const useInputModality = () => {
    const [modality, setModality] = useState("pointer");
    useEffect(() => {
        const onKeyDown = (event) => {
            if (event.key === "Tab" || event.key.startsWith("Arrow") || event.key === "Enter" || event.key === " ")
                setModality("keyboard");
        };
        const onPointerDown = () => setModality("pointer");
        window.addEventListener("keydown", onKeyDown, true);
        window.addEventListener("pointerdown", onPointerDown, true);
        return () => {
            window.removeEventListener("keydown", onKeyDown, true);
            window.removeEventListener("pointerdown", onPointerDown, true);
        };
    }, []);
    return modality;
};
