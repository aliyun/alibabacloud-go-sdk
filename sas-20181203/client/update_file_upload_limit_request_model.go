// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateFileUploadLimitRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLimit(v int64) *UpdateFileUploadLimitRequest
	GetLimit() *int64
	SetResourceDirectoryAccountId(v int64) *UpdateFileUploadLimitRequest
	GetResourceDirectoryAccountId() *int64
}

type UpdateFileUploadLimitRequest struct {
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

func (s UpdateFileUploadLimitRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateFileUploadLimitRequest) GoString() string {
	return s.String()
}

func (s *UpdateFileUploadLimitRequest) GetLimit() *int64 {
	return s.Limit
}

func (s *UpdateFileUploadLimitRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UpdateFileUploadLimitRequest) SetLimit(v int64) *UpdateFileUploadLimitRequest {
	s.Limit = &v
	return s
}

func (s *UpdateFileUploadLimitRequest) SetResourceDirectoryAccountId(v int64) *UpdateFileUploadLimitRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UpdateFileUploadLimitRequest) Validate() error {
	return dara.Validate(s)
}
