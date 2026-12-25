// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDockerhubImageRiskStatisticRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetDockerhubImageRiskStatisticRequest
	GetResourceDirectoryAccountId() *int64
	SetTypes(v []*string) *GetDockerhubImageRiskStatisticRequest
	GetTypes() []*string
}

type GetDockerhubImageRiskStatisticRequest struct {
	// The ID of member accounts in the resource folder (Alibaba Cloud account). You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The image risk types to query. This parameter is required. Specify at least one valid value. If this parameter is not specified or all specified values are invalid, the API returns HTTP 400 and error code -101.
	Types []*string `json:"Types,omitempty" xml:"Types,omitempty" type:"Repeated"`
}

func (s GetDockerhubImageRiskStatisticRequest) String() string {
	return dara.Prettify(s)
}

func (s GetDockerhubImageRiskStatisticRequest) GoString() string {
	return s.String()
}

func (s *GetDockerhubImageRiskStatisticRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetDockerhubImageRiskStatisticRequest) GetTypes() []*string {
	return s.Types
}

func (s *GetDockerhubImageRiskStatisticRequest) SetResourceDirectoryAccountId(v int64) *GetDockerhubImageRiskStatisticRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetDockerhubImageRiskStatisticRequest) SetTypes(v []*string) *GetDockerhubImageRiskStatisticRequest {
	s.Types = v
	return s
}

func (s *GetDockerhubImageRiskStatisticRequest) Validate() error {
	return dara.Validate(s)
}
