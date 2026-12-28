// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInstallAegisForLingjunShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *InstallAegisForLingjunShrinkRequest
	GetResourceDirectoryAccountId() *int64
	SetUuidsShrink(v string) *InstallAegisForLingjunShrinkRequest
	GetUuidsShrink() *string
}

type InstallAegisForLingjunShrinkRequest struct {
	// The ID of the member accounts (Alibaba Cloud account) in the resource folder.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The list of UUIDs that uniquely identify Lingjun bare metal instances.
	UuidsShrink *string `json:"Uuids,omitempty" xml:"Uuids,omitempty"`
}

func (s InstallAegisForLingjunShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s InstallAegisForLingjunShrinkRequest) GoString() string {
	return s.String()
}

func (s *InstallAegisForLingjunShrinkRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *InstallAegisForLingjunShrinkRequest) GetUuidsShrink() *string {
	return s.UuidsShrink
}

func (s *InstallAegisForLingjunShrinkRequest) SetResourceDirectoryAccountId(v int64) *InstallAegisForLingjunShrinkRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *InstallAegisForLingjunShrinkRequest) SetUuidsShrink(v string) *InstallAegisForLingjunShrinkRequest {
	s.UuidsShrink = &v
	return s
}

func (s *InstallAegisForLingjunShrinkRequest) Validate() error {
	return dara.Validate(s)
}
