// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRdTreeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetRdTreeRequest
	GetResourceDirectoryAccountId() *int64
}

type GetRdTreeRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetRdTreeRequest) String() string {
	return dara.Prettify(s)
}

func (s GetRdTreeRequest) GoString() string {
	return s.String()
}

func (s *GetRdTreeRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetRdTreeRequest) SetResourceDirectoryAccountId(v int64) *GetRdTreeRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetRdTreeRequest) Validate() error {
	return dara.Validate(s)
}
