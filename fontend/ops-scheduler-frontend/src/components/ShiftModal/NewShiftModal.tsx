import {useState} from "react";

export default function NewShiftModal({ date, onSubmit, onClose }: any) {
    const [spocName, setSpocName] = useState("")
    const [start, setStart] = useState(date + "T18:00")
    const [end, setEnd] = useState(date + "T02:00")

    return (
        <div className="modal">
            <h3>New Shift</h3>
            <input value={spocName} onChange={e => setSpocName(e.target.value)} />
            <input type="datetime-local" value={start} onChange={e => setStart(e.target.value)} />
            <input type="datetime-local" value={end} onChange={e => setEnd(e.target.value)} />
            <button onClick={() => onSubmit({ spocName, start, end })}>Create</button>
            <button onClick={onClose}>Cancel</button>
        </div>
    )
}
