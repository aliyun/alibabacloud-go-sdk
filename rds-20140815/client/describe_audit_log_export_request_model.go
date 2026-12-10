// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAuditLogExportRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *DescribeAuditLogExportRequest
	GetDBInstanceId() *string
	SetExportId(v string) *DescribeAuditLogExportRequest
	GetExportId() *string
	SetRegionId(v string) *DescribeAuditLogExportRequest
	GetRegionId() *string
}

type DescribeAuditLogExportRequest struct {
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// rm-example
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The ID of the export task.
	//
	// This parameter is required.
	//
	// example:
	//
	// example
	ExportId *string `json:"ExportId,omitempty" xml:"ExportId,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s DescribeAuditLogExportRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAuditLogExportRequest) GoString() string {
	return s.String()
}

func (s *DescribeAuditLogExportRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *DescribeAuditLogExportRequest) GetExportId() *string {
	return s.ExportId
}

func (s *DescribeAuditLogExportRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeAuditLogExportRequest) SetDBInstanceId(v string) *DescribeAuditLogExportRequest {
	s.DBInstanceId = &v
	return s
}

func (s *DescribeAuditLogExportRequest) SetExportId(v string) *DescribeAuditLogExportRequest {
	s.ExportId = &v
	return s
}

func (s *DescribeAuditLogExportRequest) SetRegionId(v string) *DescribeAuditLogExportRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeAuditLogExportRequest) Validate() error {
	return dara.Validate(s)
}
