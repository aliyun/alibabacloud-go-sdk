// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRebootMachineRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *RebootMachineRequest
	GetResourceDirectoryAccountId() *int64
	SetUuid(v string) *RebootMachineRequest
	GetUuid() *string
}

type RebootMachineRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account). You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The UUID of the server to be restarted. You can call the [DescribeCloudCenterInstances](~~DescribeCloudCenterInstances~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7151f27e-1d51-4e98-a540-8936a****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s RebootMachineRequest) String() string {
	return dara.Prettify(s)
}

func (s RebootMachineRequest) GoString() string {
	return s.String()
}

func (s *RebootMachineRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *RebootMachineRequest) GetUuid() *string {
	return s.Uuid
}

func (s *RebootMachineRequest) SetResourceDirectoryAccountId(v int64) *RebootMachineRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *RebootMachineRequest) SetUuid(v string) *RebootMachineRequest {
	s.Uuid = &v
	return s
}

func (s *RebootMachineRequest) Validate() error {
	return dara.Validate(s)
}
