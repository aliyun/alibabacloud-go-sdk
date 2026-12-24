// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPublishCronRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetPublishCronRequest
	GetResourceDirectoryAccountId() *int64
}

type GetPublishCronRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetPublishCronRequest) String() string {
	return dara.Prettify(s)
}

func (s GetPublishCronRequest) GoString() string {
	return s.String()
}

func (s *GetPublishCronRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetPublishCronRequest) SetResourceDirectoryAccountId(v int64) *GetPublishCronRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetPublishCronRequest) Validate() error {
	return dara.Validate(s)
}
