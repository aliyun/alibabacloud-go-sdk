// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeWebLockEventsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeWebLockEventsResponseBody
	GetCode() *string
	SetCount(v int32) *DescribeWebLockEventsResponseBody
	GetCount() *int32
	SetEventList(v []*DescribeWebLockEventsResponseBodyEventList) *DescribeWebLockEventsResponseBody
	GetEventList() []*DescribeWebLockEventsResponseBodyEventList
	SetMessage(v string) *DescribeWebLockEventsResponseBody
	GetMessage() *string
	SetPage(v int32) *DescribeWebLockEventsResponseBody
	GetPage() *int32
	SetPageSize(v int32) *DescribeWebLockEventsResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *DescribeWebLockEventsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeWebLockEventsResponseBody
	GetSuccess() *bool
	SetTotalCount(v int32) *DescribeWebLockEventsResponseBody
	GetTotalCount() *int32
}

type DescribeWebLockEventsResponseBody struct {
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// example:
	//
	// 10
	Count     *int32                                        `json:"Count,omitempty" xml:"Count,omitempty"`
	EventList []*DescribeWebLockEventsResponseBodyEventList `json:"EventList,omitempty" xml:"EventList,omitempty" type:"Repeated"`
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// example:
	//
	// 2
	Page *int32 `json:"Page,omitempty" xml:"Page,omitempty"`
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// example:
	//
	// 3B3F3A90-46A5-4023-A2D8-D68B14262F96
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Success   *bool   `json:"Success,omitempty" xml:"Success,omitempty"`
	// example:
	//
	// 100
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeWebLockEventsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeWebLockEventsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeWebLockEventsResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeWebLockEventsResponseBody) GetCount() *int32 {
	return s.Count
}

func (s *DescribeWebLockEventsResponseBody) GetEventList() []*DescribeWebLockEventsResponseBodyEventList {
	return s.EventList
}

func (s *DescribeWebLockEventsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeWebLockEventsResponseBody) GetPage() *int32 {
	return s.Page
}

func (s *DescribeWebLockEventsResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeWebLockEventsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeWebLockEventsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeWebLockEventsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeWebLockEventsResponseBody) SetCode(v string) *DescribeWebLockEventsResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeWebLockEventsResponseBody) SetCount(v int32) *DescribeWebLockEventsResponseBody {
	s.Count = &v
	return s
}

func (s *DescribeWebLockEventsResponseBody) SetEventList(v []*DescribeWebLockEventsResponseBodyEventList) *DescribeWebLockEventsResponseBody {
	s.EventList = v
	return s
}

func (s *DescribeWebLockEventsResponseBody) SetMessage(v string) *DescribeWebLockEventsResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeWebLockEventsResponseBody) SetPage(v int32) *DescribeWebLockEventsResponseBody {
	s.Page = &v
	return s
}

func (s *DescribeWebLockEventsResponseBody) SetPageSize(v int32) *DescribeWebLockEventsResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeWebLockEventsResponseBody) SetRequestId(v string) *DescribeWebLockEventsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeWebLockEventsResponseBody) SetSuccess(v bool) *DescribeWebLockEventsResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeWebLockEventsResponseBody) SetTotalCount(v int32) *DescribeWebLockEventsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeWebLockEventsResponseBody) Validate() error {
	if s.EventList != nil {
		for _, item := range s.EventList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeWebLockEventsResponseBodyEventList struct {
	// example:
	//
	// 10
	Count *int64 `json:"Count,omitempty" xml:"Count,omitempty"`
	// example:
	//
	// 1657178400000
	Ds *int64 `json:"Ds,omitempty" xml:"Ds,omitempty"`
	// example:
	//
	// modify
	EventName *string `json:"EventName,omitempty" xml:"EventName,omitempty"`
	// example:
	//
	// audit
	EventType *string `json:"EventType,omitempty" xml:"EventType,omitempty"`
	// example:
	//
	// 1657178400000
	GmtEvent *int64 `json:"GmtEvent,omitempty" xml:"GmtEvent,omitempty"`
	// example:
	//
	// 3555953980
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// example:
	//
	// sql-test-001
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// example:
	//
	// 8.210.XX.XX
	InternetIp *string `json:"InternetIp,omitempty" xml:"InternetIp,omitempty"`
	// example:
	//
	// 172.25.XX.XX
	IntranetIp *string `json:"IntranetIp,omitempty" xml:"IntranetIp,omitempty"`
	// example:
	//
	// medium
	Level *string `json:"Level,omitempty" xml:"Level,omitempty"`
	// example:
	//
	// Linux
	Os *string `json:"Os,omitempty" xml:"Os,omitempty"`
	// example:
	//
	// /home/admin/tomcat/aaa.log
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// example:
	//
	// cron
	ProcessName *string `json:"ProcessName,omitempty" xml:"ProcessName,omitempty"`
	// example:
	//
	// /usr/sbin/cron
	ProcessPath *string `json:"ProcessPath,omitempty" xml:"ProcessPath,omitempty"`
	// example:
	//
	// 0
	ProcessStatus *int32 `json:"ProcessStatus,omitempty" xml:"ProcessStatus,omitempty"`
	// example:
	//
	// 0
	Solution *string `json:"Solution,omitempty" xml:"Solution,omitempty"`
	// example:
	//
	// 1
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// example:
	//
	// 49e25e0f-bb51-4a5a-a1b3-13a4ddaa****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s DescribeWebLockEventsResponseBodyEventList) String() string {
	return dara.Prettify(s)
}

func (s DescribeWebLockEventsResponseBodyEventList) GoString() string {
	return s.String()
}

func (s *DescribeWebLockEventsResponseBodyEventList) GetCount() *int64 {
	return s.Count
}

func (s *DescribeWebLockEventsResponseBodyEventList) GetDs() *int64 {
	return s.Ds
}

func (s *DescribeWebLockEventsResponseBodyEventList) GetEventName() *string {
	return s.EventName
}

func (s *DescribeWebLockEventsResponseBodyEventList) GetEventType() *string {
	return s.EventType
}

func (s *DescribeWebLockEventsResponseBodyEventList) GetGmtEvent() *int64 {
	return s.GmtEvent
}

func (s *DescribeWebLockEventsResponseBodyEventList) GetId() *int64 {
	return s.Id
}

func (s *DescribeWebLockEventsResponseBodyEventList) GetInstanceName() *string {
	return s.InstanceName
}

func (s *DescribeWebLockEventsResponseBodyEventList) GetInternetIp() *string {
	return s.InternetIp
}

func (s *DescribeWebLockEventsResponseBodyEventList) GetIntranetIp() *string {
	return s.IntranetIp
}

func (s *DescribeWebLockEventsResponseBodyEventList) GetLevel() *string {
	return s.Level
}

func (s *DescribeWebLockEventsResponseBodyEventList) GetOs() *string {
	return s.Os
}

func (s *DescribeWebLockEventsResponseBodyEventList) GetPath() *string {
	return s.Path
}

func (s *DescribeWebLockEventsResponseBodyEventList) GetProcessName() *string {
	return s.ProcessName
}

func (s *DescribeWebLockEventsResponseBodyEventList) GetProcessPath() *string {
	return s.ProcessPath
}

func (s *DescribeWebLockEventsResponseBodyEventList) GetProcessStatus() *int32 {
	return s.ProcessStatus
}

func (s *DescribeWebLockEventsResponseBodyEventList) GetSolution() *string {
	return s.Solution
}

func (s *DescribeWebLockEventsResponseBodyEventList) GetStatus() *string {
	return s.Status
}

func (s *DescribeWebLockEventsResponseBodyEventList) GetUuid() *string {
	return s.Uuid
}

func (s *DescribeWebLockEventsResponseBodyEventList) SetCount(v int64) *DescribeWebLockEventsResponseBodyEventList {
	s.Count = &v
	return s
}

func (s *DescribeWebLockEventsResponseBodyEventList) SetDs(v int64) *DescribeWebLockEventsResponseBodyEventList {
	s.Ds = &v
	return s
}

func (s *DescribeWebLockEventsResponseBodyEventList) SetEventName(v string) *DescribeWebLockEventsResponseBodyEventList {
	s.EventName = &v
	return s
}

func (s *DescribeWebLockEventsResponseBodyEventList) SetEventType(v string) *DescribeWebLockEventsResponseBodyEventList {
	s.EventType = &v
	return s
}

func (s *DescribeWebLockEventsResponseBodyEventList) SetGmtEvent(v int64) *DescribeWebLockEventsResponseBodyEventList {
	s.GmtEvent = &v
	return s
}

func (s *DescribeWebLockEventsResponseBodyEventList) SetId(v int64) *DescribeWebLockEventsResponseBodyEventList {
	s.Id = &v
	return s
}

func (s *DescribeWebLockEventsResponseBodyEventList) SetInstanceName(v string) *DescribeWebLockEventsResponseBodyEventList {
	s.InstanceName = &v
	return s
}

func (s *DescribeWebLockEventsResponseBodyEventList) SetInternetIp(v string) *DescribeWebLockEventsResponseBodyEventList {
	s.InternetIp = &v
	return s
}

func (s *DescribeWebLockEventsResponseBodyEventList) SetIntranetIp(v string) *DescribeWebLockEventsResponseBodyEventList {
	s.IntranetIp = &v
	return s
}

func (s *DescribeWebLockEventsResponseBodyEventList) SetLevel(v string) *DescribeWebLockEventsResponseBodyEventList {
	s.Level = &v
	return s
}

func (s *DescribeWebLockEventsResponseBodyEventList) SetOs(v string) *DescribeWebLockEventsResponseBodyEventList {
	s.Os = &v
	return s
}

func (s *DescribeWebLockEventsResponseBodyEventList) SetPath(v string) *DescribeWebLockEventsResponseBodyEventList {
	s.Path = &v
	return s
}

func (s *DescribeWebLockEventsResponseBodyEventList) SetProcessName(v string) *DescribeWebLockEventsResponseBodyEventList {
	s.ProcessName = &v
	return s
}

func (s *DescribeWebLockEventsResponseBodyEventList) SetProcessPath(v string) *DescribeWebLockEventsResponseBodyEventList {
	s.ProcessPath = &v
	return s
}

func (s *DescribeWebLockEventsResponseBodyEventList) SetProcessStatus(v int32) *DescribeWebLockEventsResponseBodyEventList {
	s.ProcessStatus = &v
	return s
}

func (s *DescribeWebLockEventsResponseBodyEventList) SetSolution(v string) *DescribeWebLockEventsResponseBodyEventList {
	s.Solution = &v
	return s
}

func (s *DescribeWebLockEventsResponseBodyEventList) SetStatus(v string) *DescribeWebLockEventsResponseBodyEventList {
	s.Status = &v
	return s
}

func (s *DescribeWebLockEventsResponseBodyEventList) SetUuid(v string) *DescribeWebLockEventsResponseBodyEventList {
	s.Uuid = &v
	return s
}

func (s *DescribeWebLockEventsResponseBodyEventList) Validate() error {
	return dara.Validate(s)
}
