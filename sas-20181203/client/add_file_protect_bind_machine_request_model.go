// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddFileProtectBindMachineRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertUuids(v []*string) *AddFileProtectBindMachineRequest
	GetAlertUuids() []*string
	SetBlockUuids(v []*string) *AddFileProtectBindMachineRequest
	GetBlockUuids() []*string
	SetNoneUuids(v []*string) *AddFileProtectBindMachineRequest
	GetNoneUuids() []*string
	SetResourceDirectoryAccountId(v int64) *AddFileProtectBindMachineRequest
	GetResourceDirectoryAccountId() *int64
}

type AddFileProtectBindMachineRequest struct {
	// The list of servers for which the alert protection level is enabled.
	AlertUuids []*string `json:"AlertUuids,omitempty" xml:"AlertUuids,omitempty" type:"Repeated"`
	// The list of servers for which tamper-proofing is enabled.
	BlockUuids []*string `json:"BlockUuids,omitempty" xml:"BlockUuids,omitempty" type:"Repeated"`
	// The list of servers for which the file protection feature is disabled.
	NoneUuids []*string `json:"NoneUuids,omitempty" xml:"NoneUuids,omitempty" type:"Repeated"`
	// The ID of member accounts in the resource folder. The ID is an Alibaba Cloud account ID.
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s AddFileProtectBindMachineRequest) String() string {
	return dara.Prettify(s)
}

func (s AddFileProtectBindMachineRequest) GoString() string {
	return s.String()
}

func (s *AddFileProtectBindMachineRequest) GetAlertUuids() []*string {
	return s.AlertUuids
}

func (s *AddFileProtectBindMachineRequest) GetBlockUuids() []*string {
	return s.BlockUuids
}

func (s *AddFileProtectBindMachineRequest) GetNoneUuids() []*string {
	return s.NoneUuids
}

func (s *AddFileProtectBindMachineRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *AddFileProtectBindMachineRequest) SetAlertUuids(v []*string) *AddFileProtectBindMachineRequest {
	s.AlertUuids = v
	return s
}

func (s *AddFileProtectBindMachineRequest) SetBlockUuids(v []*string) *AddFileProtectBindMachineRequest {
	s.BlockUuids = v
	return s
}

func (s *AddFileProtectBindMachineRequest) SetNoneUuids(v []*string) *AddFileProtectBindMachineRequest {
	s.NoneUuids = v
	return s
}

func (s *AddFileProtectBindMachineRequest) SetResourceDirectoryAccountId(v int64) *AddFileProtectBindMachineRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *AddFileProtectBindMachineRequest) Validate() error {
	return dara.Validate(s)
}
