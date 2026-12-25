// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSecurityEventOperationStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeSecurityEventOperationStatusRequest
	GetResourceDirectoryAccountId() *int64
	SetResourceOwnerId(v int64) *DescribeSecurityEventOperationStatusRequest
	GetResourceOwnerId() *int64
	SetSecurityEventIds(v []*string) *DescribeSecurityEventOperationStatusRequest
	GetSecurityEventIds() []*string
	SetSourceIp(v string) *DescribeSecurityEventOperationStatusRequest
	GetSourceIp() *string
	SetTaskId(v int64) *DescribeSecurityEventOperationStatusRequest
	GetTaskId() *int64
}

type DescribeSecurityEventOperationStatusRequest struct {
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	ResourceOwnerId            *int64 `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The list of security alert event IDs.
	//
	// > Both TaskId and SecurityEventIds.N are required. If you specify only one of them, the service returns an HTTP 400 error (MissingTaskId or MissingSecurityEventIds).
	//
	// This parameter is required.
	//
	// example:
	//
	// ["909361"]
	SecurityEventIds []*string `json:"SecurityEventIds,omitempty" xml:"SecurityEventIds,omitempty" type:"Repeated"`
	// The IP address of the access source.
	//
	// example:
	//
	// 192.168.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// The ID of the task that handles the security alert event. You can obtain the value by calling the [HandleSecurityEvents](~~HandleSecurityEvents~~) operation. The TaskId returned in the response is the value of this parameter.
	//
	// > Both TaskId and SecurityEventIds are required. If you specify only one of them, the service returns an HTTP 400 error (MissingTaskId or MissingSecurityEventIds).
	//
	// This parameter is required.
	//
	// example:
	//
	// 12121
	TaskId *int64 `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s DescribeSecurityEventOperationStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSecurityEventOperationStatusRequest) GoString() string {
	return s.String()
}

func (s *DescribeSecurityEventOperationStatusRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeSecurityEventOperationStatusRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *DescribeSecurityEventOperationStatusRequest) GetSecurityEventIds() []*string {
	return s.SecurityEventIds
}

func (s *DescribeSecurityEventOperationStatusRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeSecurityEventOperationStatusRequest) GetTaskId() *int64 {
	return s.TaskId
}

func (s *DescribeSecurityEventOperationStatusRequest) SetResourceDirectoryAccountId(v int64) *DescribeSecurityEventOperationStatusRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeSecurityEventOperationStatusRequest) SetResourceOwnerId(v int64) *DescribeSecurityEventOperationStatusRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *DescribeSecurityEventOperationStatusRequest) SetSecurityEventIds(v []*string) *DescribeSecurityEventOperationStatusRequest {
	s.SecurityEventIds = v
	return s
}

func (s *DescribeSecurityEventOperationStatusRequest) SetSourceIp(v string) *DescribeSecurityEventOperationStatusRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeSecurityEventOperationStatusRequest) SetTaskId(v int64) *DescribeSecurityEventOperationStatusRequest {
	s.TaskId = &v
	return s
}

func (s *DescribeSecurityEventOperationStatusRequest) Validate() error {
	return dara.Validate(s)
}
