// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDockerhubImageRiskRankInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetDockerhubImageRiskRankInfoRequest
	GetResourceDirectoryAccountId() *int64
	SetTypes(v []*string) *GetDockerhubImageRiskRankInfoRequest
	GetTypes() []*string
}

type GetDockerhubImageRiskRankInfoRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud accounts).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The types of image dimensions to calculate statistics for.
	//
	// > This parameter is required. You must specify at least one valid value. If this parameter is not specified or all specified values are invalid, the API returns HTTP 400 and the error code -101.
	Types []*string `json:"Types,omitempty" xml:"Types,omitempty" type:"Repeated"`
}

func (s GetDockerhubImageRiskRankInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s GetDockerhubImageRiskRankInfoRequest) GoString() string {
	return s.String()
}

func (s *GetDockerhubImageRiskRankInfoRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetDockerhubImageRiskRankInfoRequest) GetTypes() []*string {
	return s.Types
}

func (s *GetDockerhubImageRiskRankInfoRequest) SetResourceDirectoryAccountId(v int64) *GetDockerhubImageRiskRankInfoRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetDockerhubImageRiskRankInfoRequest) SetTypes(v []*string) *GetDockerhubImageRiskRankInfoRequest {
	s.Types = v
	return s
}

func (s *GetDockerhubImageRiskRankInfoRequest) Validate() error {
	return dara.Validate(s)
}
