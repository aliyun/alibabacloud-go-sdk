// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTimeTrigger interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v int64) *TimeTrigger
	GetEndTime() *int64
	SetLaunchExpirationTime(v int32) *TimeTrigger
	GetLaunchExpirationTime() *int32
	SetLaunchTime(v string) *TimeTrigger
	GetLaunchTime() *string
	SetRecurrenceType(v string) *TimeTrigger
	GetRecurrenceType() *string
	SetRecurrenceValue(v string) *TimeTrigger
	GetRecurrenceValue() *string
	SetStartTime(v int64) *TimeTrigger
	GetStartTime() *int64
}

type TimeTrigger struct {
	// The end timestamp. Unit: milliseconds.
	//
	// example:
	//
	// 1639714800000
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The period of time during which the system retries after a scheduled task fails to be triggered. Unit: seconds. Valid values: 0 to 3600.
	//
	// example:
	//
	// 600
	LaunchExpirationTime *int32 `json:"LaunchExpirationTime,omitempty" xml:"LaunchExpirationTime,omitempty"`
	// The time when the scaling rule is executed. This parameter is required. The value is a string in the HH:MM format.
	//
	// This parameter is required.
	//
	// example:
	//
	// 17:30
	LaunchTime *string `json:"LaunchTime,omitempty" xml:"LaunchTime,omitempty"`
	// The execution type of the time-based rule. Valid values:
	//
	// - DAILY: repeats daily.
	//
	// - WEEKLY: repeats weekly.
	//
	// - MONTHLY: repeats monthly.
	//
	// example:
	//
	// WEEKLY
	RecurrenceType *string `json:"RecurrenceType,omitempty" xml:"RecurrenceType,omitempty"`
	// The recurrence value of the scheduled task. The specific value depends on the RecurrenceType setting.
	//
	// - If RecurrenceType is set to DAILY, you can specify only one value. Valid values: 1 to 31.
	//
	// - If RecurrenceType is set to WEEKLY, you can specify multiple values separated by commas (,). MON, TUE, WED, THU, FRI, SAT, and SUN represent Monday through Sunday. For example, MON,FRI,SUN represents Monday, Friday, and Sunday.
	//
	// - If RecurrenceType is set to MONTHLY, the format is A-B or A,B. Valid values of A and B: 1 to 31. If you use the A-B format, B must be greater than A.
	//
	// example:
	//
	// MON,FRI,SUN
	RecurrenceValue *string `json:"RecurrenceValue,omitempty" xml:"RecurrenceValue,omitempty"`
	// The start timestamp. This parameter is required. Unit: milliseconds.
	//
	// example:
	//
	// 1639714800000
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s TimeTrigger) String() string {
	return dara.Prettify(s)
}

func (s TimeTrigger) GoString() string {
	return s.String()
}

func (s *TimeTrigger) GetEndTime() *int64 {
	return s.EndTime
}

func (s *TimeTrigger) GetLaunchExpirationTime() *int32 {
	return s.LaunchExpirationTime
}

func (s *TimeTrigger) GetLaunchTime() *string {
	return s.LaunchTime
}

func (s *TimeTrigger) GetRecurrenceType() *string {
	return s.RecurrenceType
}

func (s *TimeTrigger) GetRecurrenceValue() *string {
	return s.RecurrenceValue
}

func (s *TimeTrigger) GetStartTime() *int64 {
	return s.StartTime
}

func (s *TimeTrigger) SetEndTime(v int64) *TimeTrigger {
	s.EndTime = &v
	return s
}

func (s *TimeTrigger) SetLaunchExpirationTime(v int32) *TimeTrigger {
	s.LaunchExpirationTime = &v
	return s
}

func (s *TimeTrigger) SetLaunchTime(v string) *TimeTrigger {
	s.LaunchTime = &v
	return s
}

func (s *TimeTrigger) SetRecurrenceType(v string) *TimeTrigger {
	s.RecurrenceType = &v
	return s
}

func (s *TimeTrigger) SetRecurrenceValue(v string) *TimeTrigger {
	s.RecurrenceValue = &v
	return s
}

func (s *TimeTrigger) SetStartTime(v int64) *TimeTrigger {
	s.StartTime = &v
	return s
}

func (s *TimeTrigger) Validate() error {
	return dara.Validate(s)
}
