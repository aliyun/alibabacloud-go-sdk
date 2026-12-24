// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOpaClusterBaseLineListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetOpaClusterBaseLineListRequest
	GetResourceDirectoryAccountId() *int64
}

type GetOpaClusterBaseLineListRequest struct {
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account. You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetOpaClusterBaseLineListRequest) String() string {
	return dara.Prettify(s)
}

func (s GetOpaClusterBaseLineListRequest) GoString() string {
	return s.String()
}

func (s *GetOpaClusterBaseLineListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetOpaClusterBaseLineListRequest) SetResourceDirectoryAccountId(v int64) *GetOpaClusterBaseLineListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetOpaClusterBaseLineListRequest) Validate() error {
	return dara.Validate(s)
}
