// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateFileUploadLimitRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLimit(v int64) *CreateFileUploadLimitRequest
	GetLimit() *int64
	SetResourceDirectoryAccountId(v int64) *CreateFileUploadLimitRequest
	GetResourceDirectoryAccountId() *int64
}

type CreateFileUploadLimitRequest struct {
	// Sets the QPS limit threshold for client file uploads. Valid values: 100 to 10000.
	//
	// This parameter is required.
	//
	// example:
	//
	// 100
	Limit *int64 `json:"Limit,omitempty" xml:"Limit,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account). You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 1766185894104675
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s CreateFileUploadLimitRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateFileUploadLimitRequest) GoString() string {
	return s.String()
}

func (s *CreateFileUploadLimitRequest) GetLimit() *int64 {
	return s.Limit
}

func (s *CreateFileUploadLimitRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateFileUploadLimitRequest) SetLimit(v int64) *CreateFileUploadLimitRequest {
	s.Limit = &v
	return s
}

func (s *CreateFileUploadLimitRequest) SetResourceDirectoryAccountId(v int64) *CreateFileUploadLimitRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateFileUploadLimitRequest) Validate() error {
	return dara.Validate(s)
}
