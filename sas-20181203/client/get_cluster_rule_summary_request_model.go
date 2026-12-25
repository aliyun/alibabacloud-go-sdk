// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetClusterRuleSummaryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *GetClusterRuleSummaryRequest
	GetClusterId() *string
	SetResourceDirectoryAccountId(v int64) *GetClusterRuleSummaryRequest
	GetResourceDirectoryAccountId() *int64
}

type GetClusterRuleSummaryRequest struct {
	// The ID of the container cluster to query.
	//
	// > You can call the [DescribeGroupedContainerInstances](~~DescribeGroupedContainerInstances~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// cc49d88d1exxx
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetClusterRuleSummaryRequest) String() string {
	return dara.Prettify(s)
}

func (s GetClusterRuleSummaryRequest) GoString() string {
	return s.String()
}

func (s *GetClusterRuleSummaryRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *GetClusterRuleSummaryRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetClusterRuleSummaryRequest) SetClusterId(v string) *GetClusterRuleSummaryRequest {
	s.ClusterId = &v
	return s
}

func (s *GetClusterRuleSummaryRequest) SetResourceDirectoryAccountId(v int64) *GetClusterRuleSummaryRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetClusterRuleSummaryRequest) Validate() error {
	return dara.Validate(s)
}
