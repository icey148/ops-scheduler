import {ReplaceShiftPayload, ShiftInstanceReplaceShiftPayload} from "@/types/calendar";
/** 查询 */
export async function fetchShifts(start: string, end: string): Promise<ShiftInstance[]> {
    const res = await fetch(`/api/shifts?start=${start}&end=${end}`);
    return res.json();
}

/** 新增（创建 series 或单次） */
export async function createShift(payload: {
    title: string;
    start: string;
    end: string;
}) {
    return fetch(`/api/shifts`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload),
    });
}

/** 更新单次 occurrence */
export async function updateOccurrence(
    id: string,
    payload: Partial<ShiftInstances>
) {
    return fetch(`/api/shifts/occurrence/${id}`, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload),
    });
}

/** 删除单次 */
export async function deleteOccurrence(id: string) {
    return fetch(`/api/shifts/occurrence/${id}`, { method: "DELETE" });
}

/** 删除整组 */
export async function deleteSeries(seriesId: string) {
    return fetch(`/api/shifts/series/${seriesId}`, { method: "DELETE" });
}
// api/api.ts
export async function replaceShift(payload: ReplaceShiftPayload) {
    const res = await fetch("/api/shifts/replace", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload),
    })

    if (!res.ok) {
        throw new Error(await res.text())
    }
}
