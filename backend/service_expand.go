package main

import "time"

func ExpandShift(
	shift OpsShift,
	rule *OpsShiftRecurrence,
	rangeStart, rangeEnd time.Time,
) []ShiftInstance {

	var out []ShiftInstance
	duration := shift.EndTime.Sub(shift.StartTime)
	current := shift.StartTime
	occurrence := 1

	for {
		if rule != nil {
			if rule.EndType == "count" && occurrence > rule.EndCount {
				break
			}
			if rule.EndType == "date" && current.After(rule.EndDate) {
				break
			}
		}

		end := current.Add(duration)

		if end.After(rangeStart) && current.Before(rangeEnd) {
			out = append(out, ShiftInstance{
				ShiftID:     shift.ID,
				Occurrence:  occurrence,
				StartTime:   current,
				EndTime:     end,
				Region:      shift.Region,
				SpocName:    shift.SpocName,
				SpocEmail:   shift.SpocEmail,
				IsRecurring: rule != nil,
				IsOvernight: current.Day() != end.Day(),
			})
		}

		if rule == nil {
			break
		}

		if rule.Frequency == "daily" {
			current = current.AddDate(0, 0, rule.Interval)
		} else {
			current = current.AddDate(0, 0, 7*rule.Interval)
		}

		occurrence++
	}

	return out
}
