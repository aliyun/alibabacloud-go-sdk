// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAuditLogSchemaRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *DescribeAuditLogSchemaRequest
	GetDBInstanceId() *string
	SetRegionId(v string) *DescribeAuditLogSchemaRequest
	GetRegionId() *string
	SetSchemaVersion(v string) *DescribeAuditLogSchemaRequest
	GetSchemaVersion() *string
}

type DescribeAuditLogSchemaRequest struct {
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
	// The schema version. If you do not specify this parameter, the latest version is returned by default.
	//
	// example:
	//
	// v1
	SchemaVersion *string `json:"SchemaVersion,omitempty" xml:"SchemaVersion,omitempty"`
}

func (s DescribeAuditLogSchemaRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAuditLogSchemaRequest) GoString() string {
	return s.String()
}

func (s *DescribeAuditLogSchemaRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *DescribeAuditLogSchemaRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeAuditLogSchemaRequest) GetSchemaVersion() *string {
	return s.SchemaVersion
}

func (s *DescribeAuditLogSchemaRequest) SetDBInstanceId(v string) *DescribeAuditLogSchemaRequest {
	s.DBInstanceId = &v
	return s
}

func (s *DescribeAuditLogSchemaRequest) SetRegionId(v string) *DescribeAuditLogSchemaRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeAuditLogSchemaRequest) SetSchemaVersion(v string) *DescribeAuditLogSchemaRequest {
	s.SchemaVersion = &v
	return s
}

func (s *DescribeAuditLogSchemaRequest) Validate() error {
	return dara.Validate(s)
}
