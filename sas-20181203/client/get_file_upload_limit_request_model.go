// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFileUploadLimitRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetFileUploadLimitRequest
	GetResourceDirectoryAccountId() *int64
}

type GetFileUploadLimitRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 1766185894104675
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetFileUploadLimitRequest) String() string {
	return dara.Prettify(s)
}

func (s GetFileUploadLimitRequest) GoString() string {
	return s.String()
}

func (s *GetFileUploadLimitRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetFileUploadLimitRequest) SetResourceDirectoryAccountId(v int64) *GetFileUploadLimitRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetFileUploadLimitRequest) Validate() error {
	return dara.Validate(s)
}
