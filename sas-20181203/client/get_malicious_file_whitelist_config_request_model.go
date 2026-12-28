// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMaliciousFileWhitelistConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfigId(v int64) *GetMaliciousFileWhitelistConfigRequest
	GetConfigId() *int64
	SetResourceDirectoryAccountId(v int64) *GetMaliciousFileWhitelistConfigRequest
	GetResourceDirectoryAccountId() *int64
}

type GetMaliciousFileWhitelistConfigRequest struct {
	// The ID of the whitelist rule for sensitive file alerts in agentless detection.
	//
	// > Note: This parameter is actually required. If it is not provided, the API returns InvalidParam (HTTP 400) with the error message The parameter configId should not be null.
	//
	// example:
	//
	// 1
	ConfigId *int64 `json:"ConfigId,omitempty" xml:"ConfigId,omitempty"`
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// >Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetMaliciousFileWhitelistConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMaliciousFileWhitelistConfigRequest) GoString() string {
	return s.String()
}

func (s *GetMaliciousFileWhitelistConfigRequest) GetConfigId() *int64 {
	return s.ConfigId
}

func (s *GetMaliciousFileWhitelistConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetMaliciousFileWhitelistConfigRequest) SetConfigId(v int64) *GetMaliciousFileWhitelistConfigRequest {
	s.ConfigId = &v
	return s
}

func (s *GetMaliciousFileWhitelistConfigRequest) SetResourceDirectoryAccountId(v int64) *GetMaliciousFileWhitelistConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetMaliciousFileWhitelistConfigRequest) Validate() error {
	return dara.Validate(s)
}
