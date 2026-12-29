// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteCycleTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfigId(v string) *DeleteCycleTaskRequest
	GetConfigId() *string
	SetResourceDirectoryAccountId(v int64) *DeleteCycleTaskRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteCycleTaskRequest struct {
	// The ID of the configuration.
	//
	// > You can call the [DescribeCycleTaskList](~~DescribeCycleTaskList~~) operation to query this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 435f626256ebf564cf5ba966a539****
	ConfigId *string `json:"ConfigId,omitempty" xml:"ConfigId,omitempty"`
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteCycleTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteCycleTaskRequest) GoString() string {
	return s.String()
}

func (s *DeleteCycleTaskRequest) GetConfigId() *string {
	return s.ConfigId
}

func (s *DeleteCycleTaskRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteCycleTaskRequest) SetConfigId(v string) *DeleteCycleTaskRequest {
	s.ConfigId = &v
	return s
}

func (s *DeleteCycleTaskRequest) SetResourceDirectoryAccountId(v int64) *DeleteCycleTaskRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteCycleTaskRequest) Validate() error {
	return dara.Validate(s)
}
