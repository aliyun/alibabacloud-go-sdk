// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iConfirmVirusEventsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOperationAll(v int32) *ConfirmVirusEventsRequest
	GetOperationAll() *int32
	SetOperationCode(v string) *ConfirmVirusEventsRequest
	GetOperationCode() *string
	SetOperationRange(v string) *ConfirmVirusEventsRequest
	GetOperationRange() *string
	SetResourceDirectoryAccountId(v int64) *ConfirmVirusEventsRequest
	GetResourceDirectoryAccountId() *int64
}

type ConfirmVirusEventsRequest struct {
	// Specifies whether to handle all alerts. Valid values:
	//
	// - **1**: Yes.
	//
	// - **0**: No.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	OperationAll *int32 `json:"OperationAll,omitempty" xml:"OperationAll,omitempty"`
	// The handling method for the alert event. Valid values:
	//
	// - **default**: Deep scan and removal.
	//
	// - **ignore**: Ignore.
	//
	// - **advance_mark_mis_info**: Add to the whitelist.
	//
	// - **manual_handled**: Manually handled.
	//
	// This parameter is required.
	//
	// example:
	//
	// default
	OperationCode *string `json:"OperationCode,omitempty" xml:"OperationCode,omitempty"`
	// The handling scope of virus defense alerts. This parameter is required when OperationAll is set to 0 and ignored when OperationAll is set to 1.
	//
	// example:
	//
	// [{\"type\":\"machine\",\"list\":[\"3aedba3d-bd4d-4dfb-bb0d-xxxxxxxxxxxx\"]}]
	OperationRange *string `json:"OperationRange,omitempty" xml:"OperationRange,omitempty"`
	// The ID of the member account in the resource folder (Alibaba Cloud account).
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ConfirmVirusEventsRequest) String() string {
	return dara.Prettify(s)
}

func (s ConfirmVirusEventsRequest) GoString() string {
	return s.String()
}

func (s *ConfirmVirusEventsRequest) GetOperationAll() *int32 {
	return s.OperationAll
}

func (s *ConfirmVirusEventsRequest) GetOperationCode() *string {
	return s.OperationCode
}

func (s *ConfirmVirusEventsRequest) GetOperationRange() *string {
	return s.OperationRange
}

func (s *ConfirmVirusEventsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ConfirmVirusEventsRequest) SetOperationAll(v int32) *ConfirmVirusEventsRequest {
	s.OperationAll = &v
	return s
}

func (s *ConfirmVirusEventsRequest) SetOperationCode(v string) *ConfirmVirusEventsRequest {
	s.OperationCode = &v
	return s
}

func (s *ConfirmVirusEventsRequest) SetOperationRange(v string) *ConfirmVirusEventsRequest {
	s.OperationRange = &v
	return s
}

func (s *ConfirmVirusEventsRequest) SetResourceDirectoryAccountId(v int64) *ConfirmVirusEventsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ConfirmVirusEventsRequest) Validate() error {
	return dara.Validate(s)
}
