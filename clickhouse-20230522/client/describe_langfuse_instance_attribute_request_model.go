// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeLangfuseInstanceAttributeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *DescribeLangfuseInstanceAttributeRequest
	GetDBInstanceId() *string
	SetRegionId(v string) *DescribeLangfuseInstanceAttributeRequest
	GetRegionId() *string
}

type DescribeLangfuseInstanceAttributeRequest struct {
	// The Langfuse instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// lfs-****
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s DescribeLangfuseInstanceAttributeRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeLangfuseInstanceAttributeRequest) GoString() string {
	return s.String()
}

func (s *DescribeLangfuseInstanceAttributeRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *DescribeLangfuseInstanceAttributeRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeLangfuseInstanceAttributeRequest) SetDBInstanceId(v string) *DescribeLangfuseInstanceAttributeRequest {
	s.DBInstanceId = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeRequest) SetRegionId(v string) *DescribeLangfuseInstanceAttributeRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeRequest) Validate() error {
	return dara.Validate(s)
}
