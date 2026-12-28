// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOperateWebLockFileEventsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDealAll(v int32) *OperateWebLockFileEventsRequest
	GetDealAll() *int32
	SetEventIds(v []*int64) *OperateWebLockFileEventsRequest
	GetEventIds() []*int64
	SetOperationCode(v string) *OperateWebLockFileEventsRequest
	GetOperationCode() *string
	SetResourceDirectoryAccountId(v int64) *OperateWebLockFileEventsRequest
	GetResourceDirectoryAccountId() *int64
}

type OperateWebLockFileEventsRequest struct {
	// Specifies whether to process all events. Valid values:
	//
	// - **1**: Yes.
	//
	// - **0**: No.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	DealAll *int32 `json:"DealAll,omitempty" xml:"DealAll,omitempty"`
	// The list of alert event IDs.
	//
	// This parameter is required.
	EventIds []*int64 `json:"EventIds,omitempty" xml:"EventIds,omitempty" type:"Repeated"`
	// Specifies the processing method for the alert event. Valid values:
	//
	// - **mark_mis_info**: Marks the event as a false positive.
	//
	// - **rm_mark_mis_info**: Unmarks the false positive.
	//
	// - **offline_handled**: Indicates that the event is processed offline.
	//
	// - **whitelist**: Adds the event to the whitelist.
	//
	// - **rm_whitelist**: Removes the event from the whitelist.
	//
	// This parameter is required.
	//
	// example:
	//
	// whitelist
	OperationCode *string `json:"OperationCode,omitempty" xml:"OperationCode,omitempty"`
	// The ID of the Resource Directory member account (Alibaba Cloud account).
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s OperateWebLockFileEventsRequest) String() string {
	return dara.Prettify(s)
}

func (s OperateWebLockFileEventsRequest) GoString() string {
	return s.String()
}

func (s *OperateWebLockFileEventsRequest) GetDealAll() *int32 {
	return s.DealAll
}

func (s *OperateWebLockFileEventsRequest) GetEventIds() []*int64 {
	return s.EventIds
}

func (s *OperateWebLockFileEventsRequest) GetOperationCode() *string {
	return s.OperationCode
}

func (s *OperateWebLockFileEventsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *OperateWebLockFileEventsRequest) SetDealAll(v int32) *OperateWebLockFileEventsRequest {
	s.DealAll = &v
	return s
}

func (s *OperateWebLockFileEventsRequest) SetEventIds(v []*int64) *OperateWebLockFileEventsRequest {
	s.EventIds = v
	return s
}

func (s *OperateWebLockFileEventsRequest) SetOperationCode(v string) *OperateWebLockFileEventsRequest {
	s.OperationCode = &v
	return s
}

func (s *OperateWebLockFileEventsRequest) SetResourceDirectoryAccountId(v int64) *OperateWebLockFileEventsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *OperateWebLockFileEventsRequest) Validate() error {
	return dara.Validate(s)
}
