import { useEffect, useState } from "react";
import { isInputModalityKeyboardKey } from "./helpers/useInputModality.isKeyboardKey";
export const useInputModality = () => {
    const [modality, setModality] = useState("pointer");
    useEffect(() => {
        const onKeyDown = (event) => {
            if (isInputModalityKeyboardKey(event.key))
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
