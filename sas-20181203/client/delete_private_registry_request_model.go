// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeletePrivateRegistryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegistryId(v int64) *DeletePrivateRegistryRequest
	GetRegistryId() *int64
	SetResourceDirectoryAccountId(v int64) *DeletePrivateRegistryRequest
	GetResourceDirectoryAccountId() *int64
}

type DeletePrivateRegistryRequest struct {
	// The image repository ID.
	//
	// >You can call the [PageImageRegistry](~~PageImageRegistry~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 22233
	RegistryId *int64 `json:"RegistryId,omitempty" xml:"RegistryId,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeletePrivateRegistryRequest) String() string {
	return dara.Prettify(s)
}

func (s DeletePrivateRegistryRequest) GoString() string {
	return s.String()
}

func (s *DeletePrivateRegistryRequest) GetRegistryId() *int64 {
	return s.RegistryId
}

func (s *DeletePrivateRegistryRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeletePrivateRegistryRequest) SetRegistryId(v int64) *DeletePrivateRegistryRequest {
	s.RegistryId = &v
	return s
}

func (s *DeletePrivateRegistryRequest) SetResourceDirectoryAccountId(v int64) *DeletePrivateRegistryRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeletePrivateRegistryRequest) Validate() error {
	return dara.Validate(s)
}
