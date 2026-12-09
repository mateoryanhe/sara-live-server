package gameevent

import "xr-game-server/core/event"

const (
	DayEvent       event.Type = "DayEvent"
	WeekEvent      event.Type = "WeekEvent"
	WeekTue0Event event.Type = "WeekTue0Event"
	MonthEvent     event.Type = "MonthEvent"
)

type DayEventData struct {
}

func NewDayEventData() *DayEventData {
	return &DayEventData{}
}

type WeekEventData struct {
}

func NewWeekEventData() *WeekEventData {
	return &WeekEventData{}
}

type WeekTue0EventData struct {
}

func NewWeekTue0EventData() *WeekTue0EventData {
	return &WeekTue0EventData{}
}

type MonthEventData struct {
}

func NewMonthEventData() *MonthEventData {
	return &MonthEventData{}
}
