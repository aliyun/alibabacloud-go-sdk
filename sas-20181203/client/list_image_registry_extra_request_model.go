// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListImageRegistryExtraRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegistryId(v int64) *ListImageRegistryExtraRequest
	GetRegistryId() *int64
	SetResourceDirectoryAccountId(v int64) *ListImageRegistryExtraRequest
	GetResourceDirectoryAccountId() *int64
}

type ListImageRegistryExtraRequest struct {
	// The ID of the image registry.
	//
	// > You can call the [PageImageRegistry](~~PageImageRegistry~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 25363
	RegistryId *int64 `json:"RegistryId,omitempty" xml:"RegistryId,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListImageRegistryExtraRequest) String() string {
	return dara.Prettify(s)
}

func (s ListImageRegistryExtraRequest) GoString() string {
	return s.String()
}

func (s *ListImageRegistryExtraRequest) GetRegistryId() *int64 {
	return s.RegistryId
}

func (s *ListImageRegistryExtraRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListImageRegistryExtraRequest) SetRegistryId(v int64) *ListImageRegistryExtraRequest {
	s.RegistryId = &v
	return s
}

func (s *ListImageRegistryExtraRequest) SetResourceDirectoryAccountId(v int64) *ListImageRegistryExtraRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListImageRegistryExtraRequest) Validate() error {
	return dara.Validate(s)
}
