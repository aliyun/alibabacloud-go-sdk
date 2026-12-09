// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAIResourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *DescribeAIResourceRequest
	GetDBInstanceId() *string
	SetProduct(v string) *DescribeAIResourceRequest
	GetProduct() *string
	SetRegionId(v string) *DescribeAIResourceRequest
	GetRegionId() *string
}

type DescribeAIResourceRequest struct {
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

func (s DescribeAIResourceRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAIResourceRequest) GoString() string {
	return s.String()
}

func (s *DescribeAIResourceRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *DescribeAIResourceRequest) GetProduct() *string {
	return s.Product
}

func (s *DescribeAIResourceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeAIResourceRequest) SetDBInstanceId(v string) *DescribeAIResourceRequest {
	s.DBInstanceId = &v
	return s
}

func (s *DescribeAIResourceRequest) SetProduct(v string) *DescribeAIResourceRequest {
	s.Product = &v
	return s
}

func (s *DescribeAIResourceRequest) SetRegionId(v string) *DescribeAIResourceRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeAIResourceRequest) Validate() error {
	return dara.Validate(s)
}
