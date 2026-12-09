// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRulesCountRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetRulesCountRequest
	GetResourceDirectoryAccountId() *int64
}

type GetRulesCountRequest struct {
	// The ID of the member account in the resource folder (Alibaba Cloud account). You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetRulesCountRequest) String() string {
	return dara.Prettify(s)
}

func (s GetRulesCountRequest) GoString() string {
	return s.String()
}

func (s *GetRulesCountRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetRulesCountRequest) SetResourceDirectoryAccountId(v int64) *GetRulesCountRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetRulesCountRequest) Validate() error {
	return dara.Validate(s)
}
