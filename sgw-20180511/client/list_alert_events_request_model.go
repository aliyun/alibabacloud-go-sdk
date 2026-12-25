// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAlertEventsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFirstTriggerTimestampEndTime(v int64) *ListAlertEventsRequest
	GetFirstTriggerTimestampEndTime() *int64
	SetFirstTriggerTimestampStartTime(v int64) *ListAlertEventsRequest
	GetFirstTriggerTimestampStartTime() *int64
	SetGatewayId(v string) *ListAlertEventsRequest
	GetGatewayId() *string
	SetGatewayRegionId(v string) *ListAlertEventsRequest
	GetGatewayRegionId() *string
	SetPageNumber(v int32) *ListAlertEventsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListAlertEventsRequest
	GetPageSize() *int32
	SetSecurityToken(v string) *ListAlertEventsRequest
	GetSecurityToken() *string
	SetShareIndexId(v string) *ListAlertEventsRequest
	GetShareIndexId() *string
	SetStatus(v string) *ListAlertEventsRequest
	GetStatus() *string
}

type ListAlertEventsRequest struct {
	// The end timestamp.
	//
	// example:
	//
	// 1761570323090
	FirstTriggerTimestampEndTime *int64 `json:"FirstTriggerTimestampEndTime,omitempty" xml:"FirstTriggerTimestampEndTime,omitempty"`
	// The start timestamp.
	//
	// example:
	//
	// 1761559501337
	FirstTriggerTimestampStartTime *int64 `json:"FirstTriggerTimestampStartTime,omitempty" xml:"FirstTriggerTimestampStartTime,omitempty"`
	// The gateway ID.
	//
	// example:
	//
	// gw-000eg44nmxbsfwbvq***
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The region ID of the gateway.
	//
	// example:
	//
	// cn-shanghai
	GatewayRegionId *string `json:"GatewayRegionId,omitempty" xml:"GatewayRegionId,omitempty"`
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
	PageSize      *int32  `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The share name.
	//
	// example:
	//
	// nfs_share
	ShareIndexId *string `json:"ShareIndexId,omitempty" xml:"ShareIndexId,omitempty"`
	// The status of the alert events to list. Valid values:
	//
	// - **alerting**: Lists only active alert events.
	//
	// - Empty: Lists all alert events.
	//
	// example:
	//
	// alerting
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListAlertEventsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAlertEventsRequest) GoString() string {
	return s.String()
}

func (s *ListAlertEventsRequest) GetFirstTriggerTimestampEndTime() *int64 {
	return s.FirstTriggerTimestampEndTime
}

func (s *ListAlertEventsRequest) GetFirstTriggerTimestampStartTime() *int64 {
	return s.FirstTriggerTimestampStartTime
}

func (s *ListAlertEventsRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *ListAlertEventsRequest) GetGatewayRegionId() *string {
	return s.GatewayRegionId
}

func (s *ListAlertEventsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListAlertEventsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListAlertEventsRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *ListAlertEventsRequest) GetShareIndexId() *string {
	return s.ShareIndexId
}

func (s *ListAlertEventsRequest) GetStatus() *string {
	return s.Status
}

func (s *ListAlertEventsRequest) SetFirstTriggerTimestampEndTime(v int64) *ListAlertEventsRequest {
	s.FirstTriggerTimestampEndTime = &v
	return s
}

func (s *ListAlertEventsRequest) SetFirstTriggerTimestampStartTime(v int64) *ListAlertEventsRequest {
	s.FirstTriggerTimestampStartTime = &v
	return s
}

func (s *ListAlertEventsRequest) SetGatewayId(v string) *ListAlertEventsRequest {
	s.GatewayId = &v
	return s
}

func (s *ListAlertEventsRequest) SetGatewayRegionId(v string) *ListAlertEventsRequest {
	s.GatewayRegionId = &v
	return s
}

func (s *ListAlertEventsRequest) SetPageNumber(v int32) *ListAlertEventsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListAlertEventsRequest) SetPageSize(v int32) *ListAlertEventsRequest {
	s.PageSize = &v
	return s
}

func (s *ListAlertEventsRequest) SetSecurityToken(v string) *ListAlertEventsRequest {
	s.SecurityToken = &v
	return s
}

func (s *ListAlertEventsRequest) SetShareIndexId(v string) *ListAlertEventsRequest {
	s.ShareIndexId = &v
	return s
}

func (s *ListAlertEventsRequest) SetStatus(v string) *ListAlertEventsRequest {
	s.Status = &v
	return s
}

func (s *ListAlertEventsRequest) Validate() error {
	return dara.Validate(s)
}
