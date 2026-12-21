// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeVulCheckTaskStatusDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeVulCheckTaskStatusDetailRequest
	GetResourceDirectoryAccountId() *int64
	SetTaskIds(v []*string) *DescribeVulCheckTaskStatusDetailRequest
	GetTaskIds() []*string
	SetTypes(v []*string) *DescribeVulCheckTaskStatusDetailRequest
	GetTypes() []*string
	SetUuid(v string) *DescribeVulCheckTaskStatusDetailRequest
	GetUuid() *string
}

type DescribeVulCheckTaskStatusDetailRequest struct {
	// The ID of the Alibaba Cloud account to which the member accounts of the resource folder belong.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The list of task IDs.
	TaskIds []*string `json:"TaskIds,omitempty" xml:"TaskIds,omitempty" type:"Repeated"`
	// The list of vulnerability types for the one-click scan.
	Types []*string `json:"Types,omitempty" xml:"Types,omitempty" type:"Repeated"`
	// The UUID of the server to query.
	//
	// This parameter is required. If this parameter is not provided, the API returns HTTP 503 with the error code ServiceUnavailable.
	//
	// example:
	//
	// 5d55af3c-35f3-4d4d-8ccc-8c5443b0****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s DescribeVulCheckTaskStatusDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeVulCheckTaskStatusDetailRequest) GoString() string {
	return s.String()
}

func (s *DescribeVulCheckTaskStatusDetailRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeVulCheckTaskStatusDetailRequest) GetTaskIds() []*string {
	return s.TaskIds
}

func (s *DescribeVulCheckTaskStatusDetailRequest) GetTypes() []*string {
	return s.Types
}

func (s *DescribeVulCheckTaskStatusDetailRequest) GetUuid() *string {
	return s.Uuid
}

func (s *DescribeVulCheckTaskStatusDetailRequest) SetResourceDirectoryAccountId(v int64) *DescribeVulCheckTaskStatusDetailRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeVulCheckTaskStatusDetailRequest) SetTaskIds(v []*string) *DescribeVulCheckTaskStatusDetailRequest {
	s.TaskIds = v
	return s
}

func (s *DescribeVulCheckTaskStatusDetailRequest) SetTypes(v []*string) *DescribeVulCheckTaskStatusDetailRequest {
	s.Types = v
	return s
}

func (s *DescribeVulCheckTaskStatusDetailRequest) SetUuid(v string) *DescribeVulCheckTaskStatusDetailRequest {
	s.Uuid = &v
	return s
}

func (s *DescribeVulCheckTaskStatusDetailRequest) Validate() error {
	return dara.Validate(s)
}
