// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCountNotScannedImageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeCountNotScannedImageRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeCountNotScannedImageRequest struct {
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeCountNotScannedImageRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeCountNotScannedImageRequest) GoString() string {
	return s.String()
}

func (s *DescribeCountNotScannedImageRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeCountNotScannedImageRequest) SetResourceDirectoryAccountId(v int64) *DescribeCountNotScannedImageRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeCountNotScannedImageRequest) Validate() error {
	return dara.Validate(s)
}
