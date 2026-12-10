// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAuditDataFreshnessRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *DescribeAuditDataFreshnessRequest
	GetDBInstanceId() *string
	SetRegionId(v string) *DescribeAuditDataFreshnessRequest
	GetRegionId() *string
}

type DescribeAuditDataFreshnessRequest struct {
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// ra-supabase-7kox9010itfcn1
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The ID of the region where the instance resides. The request uses the ApsaraDB RDS endpoint of this region.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s DescribeAuditDataFreshnessRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAuditDataFreshnessRequest) GoString() string {
	return s.String()
}

func (s *DescribeAuditDataFreshnessRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *DescribeAuditDataFreshnessRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeAuditDataFreshnessRequest) SetDBInstanceId(v string) *DescribeAuditDataFreshnessRequest {
	s.DBInstanceId = &v
	return s
}

func (s *DescribeAuditDataFreshnessRequest) SetRegionId(v string) *DescribeAuditDataFreshnessRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeAuditDataFreshnessRequest) Validate() error {
	return dara.Validate(s)
}
