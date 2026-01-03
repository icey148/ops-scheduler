// components/Calendar/ReplaceShiftDialog.tsx
import {ShiftInstance} from "@/types/types";
import {useState} from "react";
import {replaceShift} from "@/api/api";

interface Props {
    event: ShiftInstance
    onClose: () => void
    onSuccess: () => void
}

export default function ReplaceShiftDialog({ event, onClose, onSuccess }: Props) {
    const [newUserId, setNewUserId] = useState<string>("")

    async function submit() {
        await replaceShift({
            seriesId: event.seriesId!,
            occurrences: [event.date],
            newShifts: [
                {
                    date: event.date,
                    userId: newUserId,
                },
            ],
        })

        onSuccess()
        onClose()
    }

    return (
        <div className="dialog">
            <h3>Replace shift</h3>

            <div>Date: {event.date}</div>
            <div>Original: {event.userName}</div>

            <select onChange={e => setNewUserId(e.target.value)}>
                {/* options */}
            </select>

            <button onClick={submit}>Confirm</button>
            <button onClick={onClose}>Cancel</button>
        </div>
    )
}
