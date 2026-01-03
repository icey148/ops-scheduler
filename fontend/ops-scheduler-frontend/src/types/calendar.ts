// types/calendar.ts
export interface ShiftInstance {
    id: string            // 单次 shift id（或 series id + date）
    seriesId?: string     // 有则说明来自 series
    date: string          // YYYY-MM-DD
    userId: string
    userName: string
    start?: string
    end?: string
}
export interface ReplaceShiftPayload {
    seriesId: string
    occurrences: string[]     // ["2026-01-10", "2026-01-16"]
    newShifts: {
        date: string
        userId: string
        start?: string
        end?: string
    }[]
}
