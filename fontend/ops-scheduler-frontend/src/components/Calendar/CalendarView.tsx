import FullCalendar from "@fullcalendar/react";
import dayGridPlugin from "@fullcalendar/daygrid";
import interactionPlugin from "@fullcalendar/interaction";
import { ShiftInstance } from "@/types/calendar";

interface Props {
    events: ShiftInstance[];
    onCreate(start: string, end: string): void;
    onEdit(event: ShiftInstance): void;
    onDeleteOccurrence(event: ShiftInstance): void;
    onDeleteSeries(event: ShiftInstance): void;
}

export default function CalendarView(props: Props) {
    console.log( "CalendarView", props)
    return (
        <FullCalendar
            plugins={[dayGridPlugin, interactionPlugin]}
            initialView="dayGridMonth"
            selectable
            events={props.events}
            select={info => props.onCreate(info.startStr, info.endStr)}
            eventClick={info => props.onEdit(info.event.extendedProps as ShiftInstance)}
            eventDidMount={info => {
                info.el.oncontextmenu = e => {
                    e.preventDefault();
                    if (confirm("Delete this occurrence?")) {
                        props.onDeleteOccurrence(info.event.extendedProps as ShiftInstance);
                    }
                };
            }}
        />
    );
}
