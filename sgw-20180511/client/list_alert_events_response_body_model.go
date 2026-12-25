// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAlertEventsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAlertEvents(v []*ListAlertEventsResponseBodyAlertEvents) *ListAlertEventsResponseBody
	GetAlertEvents() []*ListAlertEventsResponseBodyAlertEvents
	SetCode(v string) *ListAlertEventsResponseBody
	GetCode() *string
	SetMessage(v string) *ListAlertEventsResponseBody
	GetMessage() *string
	SetPageNumber(v int32) *ListAlertEventsResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListAlertEventsResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListAlertEventsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListAlertEventsResponseBody
	GetSuccess() *bool
	SetTotalCount(v int32) *ListAlertEventsResponseBody
	GetTotalCount() *int32
}

type ListAlertEventsResponseBody struct {
	// The information about the alert events.
	AlertEvents []*ListAlertEventsResponseBodyAlertEvents `json:"AlertEvents,omitempty" xml:"AlertEvents,omitempty" type:"Repeated"`
	// The status code. A status code of 200 indicates that the request was successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The description of the request result.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The page number of the gateway list.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page in the gateway list.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 395B1136-982E-4F95-BDCE-7323FFEF499E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful.
	//
	// - true: The call was successful.
	//
	// - false: The call failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of alert events.
	//
	// example:
	//
	// 20
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListAlertEventsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAlertEventsResponseBody) GoString() string {
	return s.String()
}

func (s *ListAlertEventsResponseBody) GetAlertEvents() []*ListAlertEventsResponseBodyAlertEvents {
	return s.AlertEvents
}

func (s *ListAlertEventsResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListAlertEventsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListAlertEventsResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListAlertEventsResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListAlertEventsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAlertEventsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListAlertEventsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListAlertEventsResponseBody) SetAlertEvents(v []*ListAlertEventsResponseBodyAlertEvents) *ListAlertEventsResponseBody {
	s.AlertEvents = v
	return s
}

func (s *ListAlertEventsResponseBody) SetCode(v string) *ListAlertEventsResponseBody {
	s.Code = &v
	return s
}

func (s *ListAlertEventsResponseBody) SetMessage(v string) *ListAlertEventsResponseBody {
	s.Message = &v
	return s
}

func (s *ListAlertEventsResponseBody) SetPageNumber(v int32) *ListAlertEventsResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListAlertEventsResponseBody) SetPageSize(v int32) *ListAlertEventsResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListAlertEventsResponseBody) SetRequestId(v string) *ListAlertEventsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAlertEventsResponseBody) SetSuccess(v bool) *ListAlertEventsResponseBody {
	s.Success = &v
	return s
}

func (s *ListAlertEventsResponseBody) SetTotalCount(v int32) *ListAlertEventsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListAlertEventsResponseBody) Validate() error {
	if s.AlertEvents != nil {
		for _, item := range s.AlertEvents {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAlertEventsResponseBodyAlertEvents struct {
	// **[Deprecated]**
	//
	// example:
	//
	// ”“
	AccountId *int64 `json:"AccountId,omitempty" xml:"AccountId,omitempty"`
	// **[Deprecated]**
	//
	// example:
	//
	// ”“
	Display *bool `json:"Display,omitempty" xml:"Display,omitempty"`
	// The time when the alert was first triggered.
	//
	// example:
	//
	// 1761559501337
	FirstTriggerTimestamp *int64 `json:"FirstTriggerTimestamp,omitempty" xml:"FirstTriggerTimestamp,omitempty"`
	// The gateway ID.
	//
	// example:
	//
	// gw-000dx594q3j5o663s8nx
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// **[Deprecated]**
	//
	// example:
	//
	// ”“
	GatewayStatus *string `json:"GatewayStatus,omitempty" xml:"GatewayStatus,omitempty"`
	// The time when the alert was last triggered.
	//
	// example:
	//
	// 1761570323090
	LastTriggerTimestamp *int64 `json:"LastTriggerTimestamp,omitempty" xml:"LastTriggerTimestamp,omitempty"`
	// The alert level. Valid value: warn.
	//
	// example:
	//
	// warn
	Level *string `json:"Level,omitempty" xml:"Level,omitempty"`
	// The region ID of the gateway.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The share index ID.
	//
	// example:
	//
	// NFSnfs_share
	ShareIndexId *string `json:"ShareIndexId,omitempty" xml:"ShareIndexId,omitempty"`
	// **[Deprecated]**
	//
	// example:
	//
	// ”“
	ShareStatus *string `json:"ShareStatus,omitempty" xml:"ShareStatus,omitempty"`
	// The status of the alert event. Valid values:
	//
	// - alerting: The alert is active.
	//
	// - restored: Restored to normal.
	//
	// - gatewayDeleted: The gateway is deleted.
	//
	// - shareDeleted: The share is deleted.
	//
	// example:
	//
	// alerting
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The gateway cluster ID.
	//
	// example:
	//
	// sb-000iymnht76bdwsho0lm
	StorageBundleId *string `json:"StorageBundleId,omitempty" xml:"StorageBundleId,omitempty"`
	// The alerting type. Valid values:
	//
	// - throttling: Throttling.
	//
	// - uploadQueueFull: The upload queue is full.
	//
	// - lowMetaSpace: Insufficient metadata space.
	//
	// example:
	//
	// uploadQueueFull
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListAlertEventsResponseBodyAlertEvents) String() string {
	return dara.Prettify(s)
}

func (s ListAlertEventsResponseBodyAlertEvents) GoString() string {
	return s.String()
}

func (s *ListAlertEventsResponseBodyAlertEvents) GetAccountId() *int64 {
	return s.AccountId
}

func (s *ListAlertEventsResponseBodyAlertEvents) GetDisplay() *bool {
	return s.Display
}

func (s *ListAlertEventsResponseBodyAlertEvents) GetFirstTriggerTimestamp() *int64 {
	return s.FirstTriggerTimestamp
}

func (s *ListAlertEventsResponseBodyAlertEvents) GetGatewayId() *string {
	return s.GatewayId
}

func (s *ListAlertEventsResponseBodyAlertEvents) GetGatewayStatus() *string {
	return s.GatewayStatus
}

func (s *ListAlertEventsResponseBodyAlertEvents) GetLastTriggerTimestamp() *int64 {
	return s.LastTriggerTimestamp
}

func (s *ListAlertEventsResponseBodyAlertEvents) GetLevel() *string {
	return s.Level
}

func (s *ListAlertEventsResponseBodyAlertEvents) GetRegionId() *string {
	return s.RegionId
}

func (s *ListAlertEventsResponseBodyAlertEvents) GetShareIndexId() *string {
	return s.ShareIndexId
}

func (s *ListAlertEventsResponseBodyAlertEvents) GetShareStatus() *string {
	return s.ShareStatus
}

func (s *ListAlertEventsResponseBodyAlertEvents) GetStatus() *string {
	return s.Status
}

func (s *ListAlertEventsResponseBodyAlertEvents) GetStorageBundleId() *string {
	return s.StorageBundleId
}

func (s *ListAlertEventsResponseBodyAlertEvents) GetType() *string {
	return s.Type
}

func (s *ListAlertEventsResponseBodyAlertEvents) SetAccountId(v int64) *ListAlertEventsResponseBodyAlertEvents {
	s.AccountId = &v
	return s
}

func (s *ListAlertEventsResponseBodyAlertEvents) SetDisplay(v bool) *ListAlertEventsResponseBodyAlertEvents {
	s.Display = &v
	return s
}

func (s *ListAlertEventsResponseBodyAlertEvents) SetFirstTriggerTimestamp(v int64) *ListAlertEventsResponseBodyAlertEvents {
	s.FirstTriggerTimestamp = &v
	return s
}

func (s *ListAlertEventsResponseBodyAlertEvents) SetGatewayId(v string) *ListAlertEventsResponseBodyAlertEvents {
	s.GatewayId = &v
	return s
}

func (s *ListAlertEventsResponseBodyAlertEvents) SetGatewayStatus(v string) *ListAlertEventsResponseBodyAlertEvents {
	s.GatewayStatus = &v
	return s
}

func (s *ListAlertEventsResponseBodyAlertEvents) SetLastTriggerTimestamp(v int64) *ListAlertEventsResponseBodyAlertEvents {
	s.LastTriggerTimestamp = &v
	return s
}

func (s *ListAlertEventsResponseBodyAlertEvents) SetLevel(v string) *ListAlertEventsResponseBodyAlertEvents {
	s.Level = &v
	return s
}

func (s *ListAlertEventsResponseBodyAlertEvents) SetRegionId(v string) *ListAlertEventsResponseBodyAlertEvents {
	s.RegionId = &v
	return s
}

func (s *ListAlertEventsResponseBodyAlertEvents) SetShareIndexId(v string) *ListAlertEventsResponseBodyAlertEvents {
	s.ShareIndexId = &v
	return s
}

func (s *ListAlertEventsResponseBodyAlertEvents) SetShareStatus(v string) *ListAlertEventsResponseBodyAlertEvents {
	s.ShareStatus = &v
	return s
}

func (s *ListAlertEventsResponseBodyAlertEvents) SetStatus(v string) *ListAlertEventsResponseBodyAlertEvents {
	s.Status = &v
	return s
}

func (s *ListAlertEventsResponseBodyAlertEvents) SetStorageBundleId(v string) *ListAlertEventsResponseBodyAlertEvents {
	s.StorageBundleId = &v
	return s
}

func (s *ListAlertEventsResponseBodyAlertEvents) SetType(v string) *ListAlertEventsResponseBodyAlertEvents {
	s.Type = &v
	return s
}

func (s *ListAlertEventsResponseBodyAlertEvents) Validate() error {
	return dara.Validate(s)
}
