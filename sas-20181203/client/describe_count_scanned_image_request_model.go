// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCountScannedImageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeCountScannedImageRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeCountScannedImageRequest struct {
	// The ID of the member accounts in the resource directory or folder (Alibaba Cloud account). You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeCountScannedImageRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeCountScannedImageRequest) GoString() string {
	return s.String()
}

func (s *DescribeCountScannedImageRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeCountScannedImageRequest) SetResourceDirectoryAccountId(v int64) *DescribeCountScannedImageRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeCountScannedImageRequest) Validate() error {
	return dara.Validate(s)
}
