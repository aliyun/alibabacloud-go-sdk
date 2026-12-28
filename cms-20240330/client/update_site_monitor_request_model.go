// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSiteMonitorRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddress(v string) *UpdateSiteMonitorRequest
	GetAddress() *string
	SetCustomSchedule(v *UpdateSiteMonitorRequestCustomSchedule) *UpdateSiteMonitorRequest
	GetCustomSchedule() *UpdateSiteMonitorRequestCustomSchedule
	SetInterval(v int32) *UpdateSiteMonitorRequest
	GetInterval() *int32
	SetIntervalUnit(v string) *UpdateSiteMonitorRequest
	GetIntervalUnit() *string
	SetIspCities(v []*UpdateSiteMonitorRequestIspCities) *UpdateSiteMonitorRequest
	GetIspCities() []*UpdateSiteMonitorRequestIspCities
	SetOption(v string) *UpdateSiteMonitorRequest
	GetOption() *string
	SetTaskName(v string) *UpdateSiteMonitorRequest
	GetTaskName() *string
}

type UpdateSiteMonitorRequest struct {
	// The target address to monitor. Specify a URL, domain name, or IP address based on the probing protocol of the task.
	//
	// example:
	//
	// www.example.com
	Address *string `json:"address,omitempty" xml:"address,omitempty"`
	// The custom probing schedule, which specifies the probing days of the week, start and end hours, and time zone.
	CustomSchedule *UpdateSiteMonitorRequestCustomSchedule `json:"customSchedule,omitempty" xml:"customSchedule,omitempty" type:"Struct"`
	// The time interval between two consecutive probes. Values from 1 to 60 are interpreted as minutes, and values from 1000 to 60000 are interpreted as milliseconds. Available values in milliseconds are subject to account permissions and probe types.
	//
	// example:
	//
	// 60
	Interval *int32 `json:"interval,omitempty" xml:"interval,omitempty"`
	// The unit of the probing interval. min indicates minutes, and ms indicates milliseconds. When updating interval, the server determines the actual unit based on its value.
	//
	// example:
	//
	// min
	IntervalUnit *string `json:"intervalUnit,omitempty" xml:"intervalUnit,omitempty"`
	// The list of detection points used to perform probes. Each item describes the city, carrier, and network type of a detection point.
	IspCities []*UpdateSiteMonitorRequestIspCities `json:"ispCities,omitempty" xml:"ispCities,omitempty" type:"Repeated"`
	// The extended configuration corresponding to the probing protocol, passed as a JSON string. The supported configuration items vary depending on the probing protocol of the task.
	//
	// example:
	//
	// {"http_method":"get"}
	Option *string `json:"option,omitempty" xml:"option,omitempty"`
	// The updated name of the site monitoring task.
	//
	// example:
	//
	// test_with_api_v2
	TaskName *string `json:"taskName,omitempty" xml:"taskName,omitempty"`
}

func (s UpdateSiteMonitorRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateSiteMonitorRequest) GoString() string {
	return s.String()
}

func (s *UpdateSiteMonitorRequest) GetAddress() *string {
	return s.Address
}

func (s *UpdateSiteMonitorRequest) GetCustomSchedule() *UpdateSiteMonitorRequestCustomSchedule {
	return s.CustomSchedule
}

func (s *UpdateSiteMonitorRequest) GetInterval() *int32 {
	return s.Interval
}

func (s *UpdateSiteMonitorRequest) GetIntervalUnit() *string {
	return s.IntervalUnit
}

func (s *UpdateSiteMonitorRequest) GetIspCities() []*UpdateSiteMonitorRequestIspCities {
	return s.IspCities
}

func (s *UpdateSiteMonitorRequest) GetOption() *string {
	return s.Option
}

func (s *UpdateSiteMonitorRequest) GetTaskName() *string {
	return s.TaskName
}

func (s *UpdateSiteMonitorRequest) SetAddress(v string) *UpdateSiteMonitorRequest {
	s.Address = &v
	return s
}

func (s *UpdateSiteMonitorRequest) SetCustomSchedule(v *UpdateSiteMonitorRequestCustomSchedule) *UpdateSiteMonitorRequest {
	s.CustomSchedule = v
	return s
}

func (s *UpdateSiteMonitorRequest) SetInterval(v int32) *UpdateSiteMonitorRequest {
	s.Interval = &v
	return s
}

func (s *UpdateSiteMonitorRequest) SetIntervalUnit(v string) *UpdateSiteMonitorRequest {
	s.IntervalUnit = &v
	return s
}

func (s *UpdateSiteMonitorRequest) SetIspCities(v []*UpdateSiteMonitorRequestIspCities) *UpdateSiteMonitorRequest {
	s.IspCities = v
	return s
}

func (s *UpdateSiteMonitorRequest) SetOption(v string) *UpdateSiteMonitorRequest {
	s.Option = &v
	return s
}

func (s *UpdateSiteMonitorRequest) SetTaskName(v string) *UpdateSiteMonitorRequest {
	s.TaskName = &v
	return s
}

func (s *UpdateSiteMonitorRequest) Validate() error {
	if s.CustomSchedule != nil {
		if err := s.CustomSchedule.Validate(); err != nil {
			return err
		}
	}
	if s.IspCities != nil {
		for _, item := range s.IspCities {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateSiteMonitorRequestCustomSchedule struct {
	// The list of day numbers of the week when probes are executed.
	Days []*int32 `json:"days,omitempty" xml:"days,omitempty" type:"Repeated"`
	// The end hour of the probing period, using the time zone specified by timeZone.
	//
	// example:
	//
	// 9
	EndHour *int32 `json:"endHour,omitempty" xml:"endHour,omitempty"`
	// The start hour of the probing period, using the time zone specified by timeZone.
	//
	// example:
	//
	// 8
	StartHour *int32 `json:"startHour,omitempty" xml:"startHour,omitempty"`
	// The time zone of the probing schedule, used to interpret startHour and endHour.
	//
	// example:
	//
	// Asia/Shanghai
	TimeZone *string `json:"timeZone,omitempty" xml:"timeZone,omitempty"`
}

func (s UpdateSiteMonitorRequestCustomSchedule) String() string {
	return dara.Prettify(s)
}

func (s UpdateSiteMonitorRequestCustomSchedule) GoString() string {
	return s.String()
}

func (s *UpdateSiteMonitorRequestCustomSchedule) GetDays() []*int32 {
	return s.Days
}

func (s *UpdateSiteMonitorRequestCustomSchedule) GetEndHour() *int32 {
	return s.EndHour
}

func (s *UpdateSiteMonitorRequestCustomSchedule) GetStartHour() *int32 {
	return s.StartHour
}

func (s *UpdateSiteMonitorRequestCustomSchedule) GetTimeZone() *string {
	return s.TimeZone
}

func (s *UpdateSiteMonitorRequestCustomSchedule) SetDays(v []*int32) *UpdateSiteMonitorRequestCustomSchedule {
	s.Days = v
	return s
}

func (s *UpdateSiteMonitorRequestCustomSchedule) SetEndHour(v int32) *UpdateSiteMonitorRequestCustomSchedule {
	s.EndHour = &v
	return s
}

func (s *UpdateSiteMonitorRequestCustomSchedule) SetStartHour(v int32) *UpdateSiteMonitorRequestCustomSchedule {
	s.StartHour = &v
	return s
}

func (s *UpdateSiteMonitorRequestCustomSchedule) SetTimeZone(v string) *UpdateSiteMonitorRequestCustomSchedule {
	s.TimeZone = &v
	return s
}

func (s *UpdateSiteMonitorRequestCustomSchedule) Validate() error {
	return dara.Validate(s)
}

type UpdateSiteMonitorRequestIspCities struct {
	// The code of the city where the detection point is located.
	//
	// example:
	//
	// 571
	City *string `json:"city,omitempty" xml:"city,omitempty"`
	// The code of the carrier to which the detection point belongs. isp and city are used together to match detection points.
	//
	// example:
	//
	// 464
	Isp *string `json:"isp,omitempty" xml:"isp,omitempty"`
	// The network type of the detection point, such as IDC (data center), LASTMILE (last mile), and MOBILE (mobile network). Available types depend on the detection point and task type.
	//
	// example:
	//
	// IDC
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s UpdateSiteMonitorRequestIspCities) String() string {
	return dara.Prettify(s)
}

func (s UpdateSiteMonitorRequestIspCities) GoString() string {
	return s.String()
}

func (s *UpdateSiteMonitorRequestIspCities) GetCity() *string {
	return s.City
}

func (s *UpdateSiteMonitorRequestIspCities) GetIsp() *string {
	return s.Isp
}

func (s *UpdateSiteMonitorRequestIspCities) GetType() *string {
	return s.Type
}

func (s *UpdateSiteMonitorRequestIspCities) SetCity(v string) *UpdateSiteMonitorRequestIspCities {
	s.City = &v
	return s
}

func (s *UpdateSiteMonitorRequestIspCities) SetIsp(v string) *UpdateSiteMonitorRequestIspCities {
	s.Isp = &v
	return s
}

func (s *UpdateSiteMonitorRequestIspCities) SetType(v string) *UpdateSiteMonitorRequestIspCities {
	s.Type = &v
	return s
}

func (s *UpdateSiteMonitorRequestIspCities) Validate() error {
	return dara.Validate(s)
}
