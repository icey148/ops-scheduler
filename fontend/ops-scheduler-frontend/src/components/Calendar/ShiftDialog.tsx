import { useState } from "react";

interface Props {
    open: boolean;
    initial?: {
        title: string;
        start: string;
        end: string;
    };
    onSubmit(data: { title: string; start: string; end: string }): void;
    onClose(): void;
}

export default function ShiftDialog({ open, initial, onSubmit, onClose }: Props) {
    const [title, setTitle] = useState(initial?.title ?? "");
    const [start, setStart] = useState(initial?.start ?? "");
    const [end, setEnd] = useState(initial?.end ?? "");

    if (!open) return null;

    return (
        <div className="dialog">
            <h3>{initial ? "Edit Shift" : "New Shift"}</h3>

            <input value={title} onChange={e => setTitle(e.target.value)} placeholder="Title" />
            <input type="datetime-local" value={start} onChange={e => setStart(e.target.value)} />
            <input type="datetime-local" value={end} onChange={e => setEnd(e.target.value)} />

            <div style={{ marginTop: 10 }}>
                <button onClick={() => onSubmit({ title, start, end })}>Save1</button>
                <button onClick={onClose}>Cancel</button>
            </div>
        </div>
    );
}
