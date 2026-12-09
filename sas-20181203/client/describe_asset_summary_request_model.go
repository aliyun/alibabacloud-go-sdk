// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAssetSummaryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeAssetSummaryRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeAssetSummaryRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud accounts).
	//
	// You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeAssetSummaryRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAssetSummaryRequest) GoString() string {
	return s.String()
}

func (s *DescribeAssetSummaryRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeAssetSummaryRequest) SetResourceDirectoryAccountId(v int64) *DescribeAssetSummaryRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeAssetSummaryRequest) Validate() error {
	return dara.Validate(s)
}
