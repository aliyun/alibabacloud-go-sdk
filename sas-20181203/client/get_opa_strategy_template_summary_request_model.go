// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOpaStrategyTemplateSummaryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetOpaStrategyTemplateSummaryRequest
	GetResourceDirectoryAccountId() *int64
}

type GetOpaStrategyTemplateSummaryRequest struct {
	// The ID of the member account in the resource directory (Alibaba Cloud account).
	//
	// >You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetOpaStrategyTemplateSummaryRequest) String() string {
	return dara.Prettify(s)
}

func (s GetOpaStrategyTemplateSummaryRequest) GoString() string {
	return s.String()
}

func (s *GetOpaStrategyTemplateSummaryRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetOpaStrategyTemplateSummaryRequest) SetResourceDirectoryAccountId(v int64) *GetOpaStrategyTemplateSummaryRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetOpaStrategyTemplateSummaryRequest) Validate() error {
	return dara.Validate(s)
}
