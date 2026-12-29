// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCheckSaleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegionId(v string) *GetCheckSaleRequest
	GetRegionId() *string
	SetResourceDirectoryAccountId(v int64) *GetCheckSaleRequest
	GetResourceDirectoryAccountId() *int64
}

type GetCheckSaleRequest struct {
	// The region of the Security Center instance. Valid values:
	//
	// - **cn-hangzhou**: China
	//
	// - **ap-southeast-1**: Global (excluding China)
	//
	// example:
	//
	// cn-hangzhou
	RegionId                   *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetCheckSaleRequest) String() string {
	return dara.Prettify(s)
}

func (s GetCheckSaleRequest) GoString() string {
	return s.String()
}

func (s *GetCheckSaleRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetCheckSaleRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetCheckSaleRequest) SetRegionId(v string) *GetCheckSaleRequest {
	s.RegionId = &v
	return s
}

func (s *GetCheckSaleRequest) SetResourceDirectoryAccountId(v int64) *GetCheckSaleRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetCheckSaleRequest) Validate() error {
	return dara.Validate(s)
}
