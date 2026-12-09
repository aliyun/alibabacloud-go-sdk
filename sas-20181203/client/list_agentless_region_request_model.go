// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentlessRegionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *ListAgentlessRegionRequest
	GetResourceDirectoryAccountId() *int64
}

type ListAgentlessRegionRequest struct {
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListAgentlessRegionRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAgentlessRegionRequest) GoString() string {
	return s.String()
}

func (s *ListAgentlessRegionRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListAgentlessRegionRequest) SetResourceDirectoryAccountId(v int64) *ListAgentlessRegionRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListAgentlessRegionRequest) Validate() error {
	return dara.Validate(s)
}
