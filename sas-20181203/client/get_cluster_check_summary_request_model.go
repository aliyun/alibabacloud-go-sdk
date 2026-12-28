// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetClusterCheckSummaryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *GetClusterCheckSummaryRequest
	GetClusterId() *string
	SetResourceDirectoryAccountId(v int64) *GetClusterCheckSummaryRequest
	GetResourceDirectoryAccountId() *int64
}

type GetClusterCheckSummaryRequest struct {
	// The ID of the cluster.
	//
	// This parameter is required.
	//
	// example:
	//
	// c3aaf6c8085f84791882eef200cd2****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetClusterCheckSummaryRequest) String() string {
	return dara.Prettify(s)
}

func (s GetClusterCheckSummaryRequest) GoString() string {
	return s.String()
}

func (s *GetClusterCheckSummaryRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *GetClusterCheckSummaryRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetClusterCheckSummaryRequest) SetClusterId(v string) *GetClusterCheckSummaryRequest {
	s.ClusterId = &v
	return s
}

func (s *GetClusterCheckSummaryRequest) SetResourceDirectoryAccountId(v int64) *GetClusterCheckSummaryRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetClusterCheckSummaryRequest) Validate() error {
	return dara.Validate(s)
}
