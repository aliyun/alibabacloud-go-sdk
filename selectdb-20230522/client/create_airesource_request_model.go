// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAIResourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *CreateAIResourceRequest
	GetDBInstanceId() *string
	SetProduct(v string) *CreateAIResourceRequest
	GetProduct() *string
	SetRegionId(v string) *CreateAIResourceRequest
	GetRegionId() *string
}

type CreateAIResourceRequest struct {
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// selectdb-cn-7213cjv****
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The product ID. Default value: selectdb.
	//
	// example:
	//
	// selectdb
	Product *string `json:"Product,omitempty" xml:"Product,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s CreateAIResourceRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAIResourceRequest) GoString() string {
	return s.String()
}

func (s *CreateAIResourceRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *CreateAIResourceRequest) GetProduct() *string {
	return s.Product
}

func (s *CreateAIResourceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateAIResourceRequest) SetDBInstanceId(v string) *CreateAIResourceRequest {
	s.DBInstanceId = &v
	return s
}

func (s *CreateAIResourceRequest) SetProduct(v string) *CreateAIResourceRequest {
	s.Product = &v
	return s
}

func (s *CreateAIResourceRequest) SetRegionId(v string) *CreateAIResourceRequest {
	s.RegionId = &v
	return s
}

func (s *CreateAIResourceRequest) Validate() error {
	return dara.Validate(s)
}
