// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAIAssetSummaryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeAIAssetSummaryRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeAIAssetSummaryRequest struct {
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account. You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeAIAssetSummaryRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAIAssetSummaryRequest) GoString() string {
	return s.String()
}

func (s *DescribeAIAssetSummaryRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeAIAssetSummaryRequest) SetResourceDirectoryAccountId(v int64) *DescribeAIAssetSummaryRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeAIAssetSummaryRequest) Validate() error {
	return dara.Validate(s)
}
