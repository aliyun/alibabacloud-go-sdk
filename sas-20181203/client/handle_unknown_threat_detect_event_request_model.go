// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iHandleUnknownThreatDetectEventRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEventIdList(v []*string) *HandleUnknownThreatDetectEventRequest
	GetEventIdList() []*string
	SetHandleRemark(v string) *HandleUnknownThreatDetectEventRequest
	GetHandleRemark() *string
	SetResourceDirectoryAccountId(v int64) *HandleUnknownThreatDetectEventRequest
	GetResourceDirectoryAccountId() *int64
	SetStatus(v int32) *HandleUnknownThreatDetectEventRequest
	GetStatus() *int32
}

type HandleUnknownThreatDetectEventRequest struct {
	// The list of event IDs.
	EventIdList []*string `json:"EventIdList,omitempty" xml:"EventIdList,omitempty" type:"Repeated"`
	// The handling remark.
	//
	// example:
	//
	// Confirmed
	HandleRemark *string `json:"HandleRemark,omitempty" xml:"HandleRemark,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The event handling status. Valid values:
	//
	// - **1**: Unhandled.
	//
	// - **2**: Blocked.
	//
	// - **3**: Ignored.
	//
	// example:
	//
	// 3
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s HandleUnknownThreatDetectEventRequest) String() string {
	return dara.Prettify(s)
}

func (s HandleUnknownThreatDetectEventRequest) GoString() string {
	return s.String()
}

func (s *HandleUnknownThreatDetectEventRequest) GetEventIdList() []*string {
	return s.EventIdList
}

func (s *HandleUnknownThreatDetectEventRequest) GetHandleRemark() *string {
	return s.HandleRemark
}

func (s *HandleUnknownThreatDetectEventRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *HandleUnknownThreatDetectEventRequest) GetStatus() *int32 {
	return s.Status
}

func (s *HandleUnknownThreatDetectEventRequest) SetEventIdList(v []*string) *HandleUnknownThreatDetectEventRequest {
	s.EventIdList = v
	return s
}

func (s *HandleUnknownThreatDetectEventRequest) SetHandleRemark(v string) *HandleUnknownThreatDetectEventRequest {
	s.HandleRemark = &v
	return s
}

func (s *HandleUnknownThreatDetectEventRequest) SetResourceDirectoryAccountId(v int64) *HandleUnknownThreatDetectEventRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *HandleUnknownThreatDetectEventRequest) SetStatus(v int32) *HandleUnknownThreatDetectEventRequest {
	s.Status = &v
	return s
}

func (s *HandleUnknownThreatDetectEventRequest) Validate() error {
	return dara.Validate(s)
}
