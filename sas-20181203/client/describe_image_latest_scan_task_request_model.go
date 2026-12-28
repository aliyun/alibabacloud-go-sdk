// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeImageLatestScanTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDigest(v string) *DescribeImageLatestScanTaskRequest
	GetDigest() *string
	SetResourceDirectoryAccountId(v int64) *DescribeImageLatestScanTaskRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeImageLatestScanTaskRequest struct {
	// The digest value of the image.
	//
	// This parameter is required.
	//
	// example:
	//
	// 8f0fbdb41d3d1ade4ffdf21558443f4c03342010563bb8c43ccc09594d50****
	Digest *string `json:"Digest,omitempty" xml:"Digest,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeImageLatestScanTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeImageLatestScanTaskRequest) GoString() string {
	return s.String()
}

func (s *DescribeImageLatestScanTaskRequest) GetDigest() *string {
	return s.Digest
}

func (s *DescribeImageLatestScanTaskRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeImageLatestScanTaskRequest) SetDigest(v string) *DescribeImageLatestScanTaskRequest {
	s.Digest = &v
	return s
}

func (s *DescribeImageLatestScanTaskRequest) SetResourceDirectoryAccountId(v int64) *DescribeImageLatestScanTaskRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeImageLatestScanTaskRequest) Validate() error {
	return dara.Validate(s)
}
