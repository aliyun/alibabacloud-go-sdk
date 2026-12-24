// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetUserLangRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetUserLangRequest
	GetResourceDirectoryAccountId() *int64
}

type GetUserLangRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetUserLangRequest) String() string {
	return dara.Prettify(s)
}

func (s GetUserLangRequest) GoString() string {
	return s.String()
}

func (s *GetUserLangRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetUserLangRequest) SetResourceDirectoryAccountId(v int64) *GetUserLangRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetUserLangRequest) Validate() error {
	return dara.Validate(s)
}
