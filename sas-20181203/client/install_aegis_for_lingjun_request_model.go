// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInstallAegisForLingjunRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *InstallAegisForLingjunRequest
	GetResourceDirectoryAccountId() *int64
	SetUuids(v []*string) *InstallAegisForLingjunRequest
	GetUuids() []*string
}

type InstallAegisForLingjunRequest struct {
	// The ID of the member accounts (Alibaba Cloud account) in the resource folder.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The list of UUIDs that uniquely identify Lingjun bare metal instances.
	Uuids []*string `json:"Uuids,omitempty" xml:"Uuids,omitempty" type:"Repeated"`
}

func (s InstallAegisForLingjunRequest) String() string {
	return dara.Prettify(s)
}

func (s InstallAegisForLingjunRequest) GoString() string {
	return s.String()
}

func (s *InstallAegisForLingjunRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *InstallAegisForLingjunRequest) GetUuids() []*string {
	return s.Uuids
}

func (s *InstallAegisForLingjunRequest) SetResourceDirectoryAccountId(v int64) *InstallAegisForLingjunRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *InstallAegisForLingjunRequest) SetUuids(v []*string) *InstallAegisForLingjunRequest {
	s.Uuids = v
	return s
}

func (s *InstallAegisForLingjunRequest) Validate() error {
	return dara.Validate(s)
}
