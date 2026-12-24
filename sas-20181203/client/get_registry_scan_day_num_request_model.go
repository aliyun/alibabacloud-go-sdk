// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRegistryScanDayNumRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetRegistryScanDayNumRequest
	GetResourceDirectoryAccountId() *int64
}

type GetRegistryScanDayNumRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetRegistryScanDayNumRequest) String() string {
	return dara.Prettify(s)
}

func (s GetRegistryScanDayNumRequest) GoString() string {
	return s.String()
}

func (s *GetRegistryScanDayNumRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetRegistryScanDayNumRequest) SetResourceDirectoryAccountId(v int64) *GetRegistryScanDayNumRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetRegistryScanDayNumRequest) Validate() error {
	return dara.Validate(s)
}
