// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListStatPeriodsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListStatPeriodsResponseBody
	GetCode() *string
	SetData(v *ListStatPeriodsResponseBodyData) *ListStatPeriodsResponseBody
	GetData() *ListStatPeriodsResponseBodyData
	SetHttpStatusCode(v int32) *ListStatPeriodsResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *ListStatPeriodsResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListStatPeriodsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListStatPeriodsResponseBody
	GetSuccess() *bool
}

type ListStatPeriodsResponseBody struct {
	// The result code of the request. If the request fails, check Message together with this code to troubleshoot parameter, permission, or business validation errors.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The paginated results returned based on the filtering conditions, including TotalCount and Items on the current page.
	Data *ListStatPeriodsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code of the request. The business success depends on Success and the specific operation result.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The result message of the request. If the request fails, check Code and RequestId together with this message to locate the issue.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The tracking ID of the request. Provide this value when troubleshooting API errors. Do not use it as a model ID or an asynchronous query credential.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. If the value is false, check Code and Message. If the value is true, read Data.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListStatPeriodsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListStatPeriodsResponseBody) GoString() string {
	return s.String()
}

func (s *ListStatPeriodsResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListStatPeriodsResponseBody) GetData() *ListStatPeriodsResponseBodyData {
	return s.Data
}

func (s *ListStatPeriodsResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListStatPeriodsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListStatPeriodsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListStatPeriodsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListStatPeriodsResponseBody) SetCode(v string) *ListStatPeriodsResponseBody {
	s.Code = &v
	return s
}

func (s *ListStatPeriodsResponseBody) SetData(v *ListStatPeriodsResponseBodyData) *ListStatPeriodsResponseBody {
	s.Data = v
	return s
}

func (s *ListStatPeriodsResponseBody) SetHttpStatusCode(v int32) *ListStatPeriodsResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListStatPeriodsResponseBody) SetMessage(v string) *ListStatPeriodsResponseBody {
	s.Message = &v
	return s
}

func (s *ListStatPeriodsResponseBody) SetRequestId(v string) *ListStatPeriodsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListStatPeriodsResponseBody) SetSuccess(v bool) *ListStatPeriodsResponseBody {
	s.Success = &v
	return s
}

func (s *ListStatPeriodsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListStatPeriodsResponseBodyData struct {
	// The list of statistical periods on the current page. An empty array is returned if no matching records are found or the last page is exceeded.
	Items []*ListStatPeriodsResponseBodyDataItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// The total number of entries that meet the filtering conditions. You can stop pagination when the number of retrieved entries reaches this value.
	//
	// example:
	//
	// 13
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListStatPeriodsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListStatPeriodsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListStatPeriodsResponseBodyData) GetItems() []*ListStatPeriodsResponseBodyDataItems {
	return s.Items
}

func (s *ListStatPeriodsResponseBodyData) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListStatPeriodsResponseBodyData) SetItems(v []*ListStatPeriodsResponseBodyDataItems) *ListStatPeriodsResponseBodyData {
	s.Items = v
	return s
}

func (s *ListStatPeriodsResponseBodyData) SetTotalCount(v int32) *ListStatPeriodsResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListStatPeriodsResponseBodyData) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListStatPeriodsResponseBodyDataItems struct {
	// The code of the associated calendar. This can be empty if no calendar is associated. You only need to pass StatPeriodId when creating a derived metric.
	//
	// example:
	//
	// trade_calendar
	CalendarCode *string `json:"CalendarCode,omitempty" xml:"CalendarCode,omitempty"`
	// The name of the associated calendar. This can be empty if no calendar is associated.
	//
	// example:
	//
	// Trading calendar
	CalendarName *string `json:"CalendarName,omitempty" xml:"CalendarName,omitempty"`
	// The business description of the statistical period.
	//
	// example:
	//
	// Last 1 day
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The Chinese name of the statistical period.
	//
	// example:
	//
	// 最近1天
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The English name of the statistical period.
	//
	// example:
	//
	// 1d
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The end boundary defined for the statistical period. Read this together with PeriodStart and PeriodType.
	//
	// example:
	//
	// \"${bizdate}\"
	PeriodEnd *string `json:"PeriodEnd,omitempty" xml:"PeriodEnd,omitempty"`
	// The start boundary defined for the statistical period. Read this together with PeriodEnd and PeriodType.
	//
	// example:
	//
	// \"${bizdate}\"
	PeriodStart *string `json:"PeriodStart,omitempty" xml:"PeriodStart,omitempty"`
	// The time granularity of the statistical period. Valid values: DAY (day), HOUR (hour), and MINUTE (minute).
	//
	// example:
	//
	// DAY
	PeriodType *string `json:"PeriodType,omitempty" xml:"PeriodType,omitempty"`
	// The statistical period ID. Use the same StatPeriodId in GetDerivedIndexOptions and BatchCreateDerivedIndexes.
	//
	// example:
	//
	// 120024
	StatPeriodId *int64 `json:"StatPeriodId,omitempty" xml:"StatPeriodId,omitempty"`
}

func (s ListStatPeriodsResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s ListStatPeriodsResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *ListStatPeriodsResponseBodyDataItems) GetCalendarCode() *string {
	return s.CalendarCode
}

func (s *ListStatPeriodsResponseBodyDataItems) GetCalendarName() *string {
	return s.CalendarName
}

func (s *ListStatPeriodsResponseBodyDataItems) GetDescription() *string {
	return s.Description
}

func (s *ListStatPeriodsResponseBodyDataItems) GetDisplayName() *string {
	return s.DisplayName
}

func (s *ListStatPeriodsResponseBodyDataItems) GetName() *string {
	return s.Name
}

func (s *ListStatPeriodsResponseBodyDataItems) GetPeriodEnd() *string {
	return s.PeriodEnd
}

func (s *ListStatPeriodsResponseBodyDataItems) GetPeriodStart() *string {
	return s.PeriodStart
}

func (s *ListStatPeriodsResponseBodyDataItems) GetPeriodType() *string {
	return s.PeriodType
}

func (s *ListStatPeriodsResponseBodyDataItems) GetStatPeriodId() *int64 {
	return s.StatPeriodId
}

func (s *ListStatPeriodsResponseBodyDataItems) SetCalendarCode(v string) *ListStatPeriodsResponseBodyDataItems {
	s.CalendarCode = &v
	return s
}

func (s *ListStatPeriodsResponseBodyDataItems) SetCalendarName(v string) *ListStatPeriodsResponseBodyDataItems {
	s.CalendarName = &v
	return s
}

func (s *ListStatPeriodsResponseBodyDataItems) SetDescription(v string) *ListStatPeriodsResponseBodyDataItems {
	s.Description = &v
	return s
}

func (s *ListStatPeriodsResponseBodyDataItems) SetDisplayName(v string) *ListStatPeriodsResponseBodyDataItems {
	s.DisplayName = &v
	return s
}

func (s *ListStatPeriodsResponseBodyDataItems) SetName(v string) *ListStatPeriodsResponseBodyDataItems {
	s.Name = &v
	return s
}

func (s *ListStatPeriodsResponseBodyDataItems) SetPeriodEnd(v string) *ListStatPeriodsResponseBodyDataItems {
	s.PeriodEnd = &v
	return s
}

func (s *ListStatPeriodsResponseBodyDataItems) SetPeriodStart(v string) *ListStatPeriodsResponseBodyDataItems {
	s.PeriodStart = &v
	return s
}

func (s *ListStatPeriodsResponseBodyDataItems) SetPeriodType(v string) *ListStatPeriodsResponseBodyDataItems {
	s.PeriodType = &v
	return s
}

func (s *ListStatPeriodsResponseBodyDataItems) SetStatPeriodId(v int64) *ListStatPeriodsResponseBodyDataItems {
	s.StatPeriodId = &v
	return s
}

func (s *ListStatPeriodsResponseBodyDataItems) Validate() error {
	return dara.Validate(s)
}
