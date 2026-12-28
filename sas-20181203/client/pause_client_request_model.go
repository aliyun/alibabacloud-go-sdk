// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPauseClientRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *PauseClientRequest
	GetResourceDirectoryAccountId() *int64
	SetUuids(v string) *PauseClientRequest
	GetUuids() *string
	SetValue(v string) *PauseClientRequest
	GetValue() *string
}

type PauseClientRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The list of servers for which you want to start or pause the agent.
	//
	// > The value of this parameter must be in the standard UUID format (8-4-4-4-12) and must reference an asset registered in the Security Center asset list. You can call the [DescribeCloudCenterInstances](~~DescribeCloudCenterInstances~~) operation to obtain the UUID from the Instances[].Uuid field in the response.
	//
	// This parameter is required.
	//
	// example:
	//
	// 71046acb-8bff-4c3b-9163-24deb007****
	Uuids *string `json:"Uuids,omitempty" xml:"Uuids,omitempty"`
	// The enabling status of the agent. Valid values:
	//
	// - **0**: Shutdown.
	//
	// - **1**: Enabled.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s PauseClientRequest) String() string {
	return dara.Prettify(s)
}

func (s PauseClientRequest) GoString() string {
	return s.String()
}

func (s *PauseClientRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *PauseClientRequest) GetUuids() *string {
	return s.Uuids
}

func (s *PauseClientRequest) GetValue() *string {
	return s.Value
}

func (s *PauseClientRequest) SetResourceDirectoryAccountId(v int64) *PauseClientRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *PauseClientRequest) SetUuids(v string) *PauseClientRequest {
	s.Uuids = &v
	return s
}

func (s *PauseClientRequest) SetValue(v string) *PauseClientRequest {
	s.Value = &v
	return s
}

func (s *PauseClientRequest) Validate() error {
	return dara.Validate(s)
}
