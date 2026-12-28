// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVulWhitelistRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetVulWhitelistRequest
	GetResourceDirectoryAccountId() *int64
	SetVulWhitelistId(v int64) *GetVulWhitelistRequest
	GetVulWhitelistId() *int64
}

type GetVulWhitelistRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The ID of the vulnerability whitelist.
	//
	// > Call the [DescribeVulWhitelist](~~DescribeVulWhitelist~~) operation to obtain this parameter. If DescribeVulWhitelist returns an empty list, call [ModifyCreateVulWhitelist](~~ModifyCreateVulWhitelist~~) to create a whitelist entry first, and then obtain its ID. The ID must belong to an existing whitelist record under the current account. Otherwise, the VulWhitelistNotExist error is returned.
	//
	// example:
	//
	// 1275
	VulWhitelistId *int64 `json:"VulWhitelistId,omitempty" xml:"VulWhitelistId,omitempty"`
}

func (s GetVulWhitelistRequest) String() string {
	return dara.Prettify(s)
}

func (s GetVulWhitelistRequest) GoString() string {
	return s.String()
}

func (s *GetVulWhitelistRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetVulWhitelistRequest) GetVulWhitelistId() *int64 {
	return s.VulWhitelistId
}

func (s *GetVulWhitelistRequest) SetResourceDirectoryAccountId(v int64) *GetVulWhitelistRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetVulWhitelistRequest) SetVulWhitelistId(v int64) *GetVulWhitelistRequest {
	s.VulWhitelistId = &v
	return s
}

func (s *GetVulWhitelistRequest) Validate() error {
	return dara.Validate(s)
}
