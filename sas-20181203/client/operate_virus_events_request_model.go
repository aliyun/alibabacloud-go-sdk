// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOperateVirusEventsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOperationAll(v int32) *OperateVirusEventsRequest
	GetOperationAll() *int32
	SetOperationCode(v string) *OperateVirusEventsRequest
	GetOperationCode() *string
	SetOperationRange(v string) *OperateVirusEventsRequest
	GetOperationRange() *string
	SetResourceDirectoryAccountId(v int64) *OperateVirusEventsRequest
	GetResourceDirectoryAccountId() *int64
}

type OperateVirusEventsRequest struct {
	// Specifies whether to process all alerts. Valid values:
	//
	// - **1**: Yes.
	//
	// - **0**: No.
	//
	// If this parameter is set to 0 (No), you must also specify the operation scope by using the OperationRange parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	OperationAll *int32 `json:"OperationAll,omitempty" xml:"OperationAll,omitempty"`
	// The operation to perform on the alert event. Valid values:
	//
	// - **default**: Deep scan.
	//
	// - **ignore**: Ignore.
	//
	// - **advance_mark_mis_info**: Add to whitelist.
	//
	// - **manual_handled**: Manually processed.
	//
	// This parameter is required.
	//
	// example:
	//
	// default
	OperationCode *string `json:"OperationCode,omitempty" xml:"OperationCode,omitempty"`
	// The scope of the operation.
	//
	// This parameter is required when OperationAll is set to 0. If this parameter is not provided, the service returns an HTTP 400 fault with the error message "illegal parameter operationRange".
	//
	// example:
	//
	// [{\"type\":\"machine\",\"list\":[\"xxxxxxxxx-4cbf-4ca6-a1b7-8a09d1f86ab0\"]}]
	OperationRange *string `json:"OperationRange,omitempty" xml:"OperationRange,omitempty"`
	// The ID of the member accounts in the resource folder. The ID is an Alibaba Cloud account ID.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s OperateVirusEventsRequest) String() string {
	return dara.Prettify(s)
}

func (s OperateVirusEventsRequest) GoString() string {
	return s.String()
}

func (s *OperateVirusEventsRequest) GetOperationAll() *int32 {
	return s.OperationAll
}

func (s *OperateVirusEventsRequest) GetOperationCode() *string {
	return s.OperationCode
}

func (s *OperateVirusEventsRequest) GetOperationRange() *string {
	return s.OperationRange
}

func (s *OperateVirusEventsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *OperateVirusEventsRequest) SetOperationAll(v int32) *OperateVirusEventsRequest {
	s.OperationAll = &v
	return s
}

func (s *OperateVirusEventsRequest) SetOperationCode(v string) *OperateVirusEventsRequest {
	s.OperationCode = &v
	return s
}

func (s *OperateVirusEventsRequest) SetOperationRange(v string) *OperateVirusEventsRequest {
	s.OperationRange = &v
	return s
}

func (s *OperateVirusEventsRequest) SetResourceDirectoryAccountId(v int64) *OperateVirusEventsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *OperateVirusEventsRequest) Validate() error {
	return dara.Validate(s)
}
