// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRefreshRegistryTokenRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegistryId(v int64) *RefreshRegistryTokenRequest
	GetRegistryId() *int64
	SetResourceDirectoryAccountId(v int64) *RefreshRegistryTokenRequest
	GetResourceDirectoryAccountId() *int64
}

type RefreshRegistryTokenRequest struct {
	// The image registry ID. You can call the [PageImageRegistry](~~PageImageRegistry~~) operation to retrieve this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	RegistryId *int64 `json:"RegistryId,omitempty" xml:"RegistryId,omitempty"`
	// The ID of the member account in the resource folder, which is an Alibaba Cloud account. You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s RefreshRegistryTokenRequest) String() string {
	return dara.Prettify(s)
}

func (s RefreshRegistryTokenRequest) GoString() string {
	return s.String()
}

func (s *RefreshRegistryTokenRequest) GetRegistryId() *int64 {
	return s.RegistryId
}

func (s *RefreshRegistryTokenRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *RefreshRegistryTokenRequest) SetRegistryId(v int64) *RefreshRegistryTokenRequest {
	s.RegistryId = &v
	return s
}

func (s *RefreshRegistryTokenRequest) SetResourceDirectoryAccountId(v int64) *RefreshRegistryTokenRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *RefreshRegistryTokenRequest) Validate() error {
	return dara.Validate(s)
}
