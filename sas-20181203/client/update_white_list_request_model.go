// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateWhiteListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegistryId(v int64) *UpdateWhiteListRequest
	GetRegistryId() *int64
	SetResourceDirectoryAccountId(v int64) *UpdateWhiteListRequest
	GetResourceDirectoryAccountId() *int64
	SetWhiteList(v string) *UpdateWhiteListRequest
	GetWhiteList() *string
}

type UpdateWhiteListRequest struct {
	// The ID of the image repository.
	//
	// You can call the [PageImageRegistry](~~PageImageRegistry~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 19882
	RegistryId *int64 `json:"RegistryId,omitempty" xml:"RegistryId,omitempty"`
	// The ID of the member account in the resource directory. The member account is an Alibaba Cloud account.
	//
	// You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The whitelist. If multiple IP addresses are added to the whitelist, separate them with semicolons (;). You can add up to 20 IP addresses. Each address can be a single IPv4 address or a CIDR block. Only the /8, /16, and /24 subnet masks are supported. If you use commas (,) as separators, the verification fails and the IllegalParameter error (HTTP 400, error code -101) is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// 192.168.XXX.XXX;192.180.XXX.XXX
	WhiteList *string `json:"WhiteList,omitempty" xml:"WhiteList,omitempty"`
}

func (s UpdateWhiteListRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateWhiteListRequest) GoString() string {
	return s.String()
}

func (s *UpdateWhiteListRequest) GetRegistryId() *int64 {
	return s.RegistryId
}

func (s *UpdateWhiteListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UpdateWhiteListRequest) GetWhiteList() *string {
	return s.WhiteList
}

func (s *UpdateWhiteListRequest) SetRegistryId(v int64) *UpdateWhiteListRequest {
	s.RegistryId = &v
	return s
}

func (s *UpdateWhiteListRequest) SetResourceDirectoryAccountId(v int64) *UpdateWhiteListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UpdateWhiteListRequest) SetWhiteList(v string) *UpdateWhiteListRequest {
	s.WhiteList = &v
	return s
}

func (s *UpdateWhiteListRequest) Validate() error {
	return dara.Validate(s)
}
