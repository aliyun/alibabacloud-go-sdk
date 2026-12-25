// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteMaliciousFileWhitelistConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfigId(v int64) *DeleteMaliciousFileWhitelistConfigRequest
	GetConfigId() *int64
	SetResourceDirectoryAccountId(v int64) *DeleteMaliciousFileWhitelistConfigRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteMaliciousFileWhitelistConfigRequest struct {
	// The ID of the whitelist rule for sensitive file alerts in agentless detection. You can call the [ListMaliciousFileWhitelistConfigs](~~ListMaliciousFileWhitelistConfigs~~) operation to obtain the ID of the whitelist rule for sensitive files.
	//
	// example:
	//
	// 1
	ConfigId *int64 `json:"ConfigId,omitempty" xml:"ConfigId,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account). You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteMaliciousFileWhitelistConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteMaliciousFileWhitelistConfigRequest) GoString() string {
	return s.String()
}

func (s *DeleteMaliciousFileWhitelistConfigRequest) GetConfigId() *int64 {
	return s.ConfigId
}

func (s *DeleteMaliciousFileWhitelistConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteMaliciousFileWhitelistConfigRequest) SetConfigId(v int64) *DeleteMaliciousFileWhitelistConfigRequest {
	s.ConfigId = &v
	return s
}

func (s *DeleteMaliciousFileWhitelistConfigRequest) SetResourceDirectoryAccountId(v int64) *DeleteMaliciousFileWhitelistConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteMaliciousFileWhitelistConfigRequest) Validate() error {
	return dara.Validate(s)
}
