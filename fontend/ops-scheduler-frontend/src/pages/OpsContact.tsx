import { useEffect, useState } from "react";
import CalendarView from "@/components/Calendar/CalendarView";
import ShiftDialog from "@/components/Calendar/ShiftDialog";
import {
    fetchShifts,
    createShift,
    updateOccurrence,
    deleteOccurrence,
    deleteSeries,
} from "@/api/api";
import { ShiftInstance } from "@/types/calendar";

export default function OpsContact() {
    const [events, setEvents] = useState<ShiftInstance[]>([]);
    const [dialog, setDialog] = useState<null | {
        id?: string;
        start: string;
        end: string;
        title?: string;
    }>(null);

    async function load() {
        const res = await fetchShifts(
            new Date().toISOString(),
            new Date(Date.now() + 30 * 86400000).toISOString()
        );

        const events = res.data.map(mapShiftToEvent);
        setEvents(events);
        console.log(events);
    }

    function mapShiftToEvent(shift: any): ShiftInstance {
        return {
            id: shift.shiftId,                 // 👈 后端 → FullCalendar
            seriesId: shift.shiftId,            // 如果你现在还没区分 series
            title: shift.spocName || shift.region || "OPS Shift",
            start: shift.startTime,
            end: shift.endTime,
            editable: true,
        };
    }

    useEffect(() => {
        load();
    }, []);

    return (
        <>
            <CalendarView
                events={events}
                onCreate={(start, end) => setDialog({ start, end })}
                onEdit={e => setDialog({ id: e.id, title: e.title, start: e.start, end: e.end })}
                onDeleteOccurrence={async e => {
                    await deleteOccurrence(e.id);
                    load();
                }}
                onDeleteSeries={async e => {
                    await deleteSeries(e.seriesId);
                    load();
                }}
            />

            <ShiftDialog
                open={!!dialog}
                initial={dialog ?? undefined}
                onClose={() => setDialog(null)}
                onSubmit={async data => {
                    console.log("sub",dialog)
                    if (dialog?.id) {
                        await updateOccurrence(dialog.id, data);
                    } else {
                        await createShift(data);
                    }
                    setDialog(null);
                    load();
                }}
            />
        </>
    );
}
