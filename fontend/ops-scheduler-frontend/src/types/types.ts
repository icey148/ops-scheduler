export interface ShiftInstance {
    shiftId: string
    occurrence: number

    startTime: string
    endTime: string

    region: string
    spocName: string
    spocEmail: string

    isRecurring: boolean
    isOvernight: boolean
}
