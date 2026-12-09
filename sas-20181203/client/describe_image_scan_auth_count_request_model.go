// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeImageScanAuthCountRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeImageScanAuthCountRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeImageScanAuthCountRequest struct {
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account ID.
	//
	// >Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeImageScanAuthCountRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeImageScanAuthCountRequest) GoString() string {
	return s.String()
}

func (s *DescribeImageScanAuthCountRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeImageScanAuthCountRequest) SetResourceDirectoryAccountId(v int64) *DescribeImageScanAuthCountRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeImageScanAuthCountRequest) Validate() error {
	return dara.Validate(s)
}
