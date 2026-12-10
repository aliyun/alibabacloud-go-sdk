// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAuditLogExportShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateAuditLogExportShrinkRequest
	GetClientToken() *string
	SetDBInstanceId(v string) *CreateAuditLogExportShrinkRequest
	GetDBInstanceId() *string
	SetEndTime(v string) *CreateAuditLogExportShrinkRequest
	GetEndTime() *string
	SetExportFormat(v string) *CreateAuditLogExportShrinkRequest
	GetExportFormat() *string
	SetFieldsShrink(v string) *CreateAuditLogExportShrinkRequest
	GetFieldsShrink() *string
	SetFilterShrink(v string) *CreateAuditLogExportShrinkRequest
	GetFilterShrink() *string
	SetOrderByShrink(v string) *CreateAuditLogExportShrinkRequest
	GetOrderByShrink() *string
	SetRegionId(v string) *CreateAuditLogExportShrinkRequest
	GetRegionId() *string
	SetStartTime(v string) *CreateAuditLogExportShrinkRequest
	GetStartTime() *string
}

type CreateAuditLogExportShrinkRequest struct {
	// The idempotency token. The same token for the same instance returns the same export task.
	//
	// This parameter is required.
	//
	// example:
	//
	// example-export-request-1
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// rm-example
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The end time of the export task. The time must be in RFC 3339 format.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The export format. Valid values: CSV, JSONL, and PARQUET. Default value: CSV.
	//
	// example:
	//
	// CSV
	ExportFormat *string `json:"ExportFormat,omitempty" xml:"ExportFormat,omitempty"`
	// The list of fields to export.
	//
	// example:
	//
	// ["account","db_name","sql_command_type"]
	FieldsShrink *string `json:"Fields,omitempty" xml:"Fields,omitempty"`
	// The filter conditions. The conditions must be consistent with those in QueryAuditLogs.
	//
	// example:
	//
	// {"Operator":"EQ","Field":"account","Value":"example_user","Values":["example_user"],"Filters":[{"Operator":"EQ","Field":"account","Value":"example_user"}]}
	FilterShrink *string `json:"Filter,omitempty" xml:"Filter,omitempty"`
	// The list of sorting rules.
	//
	// example:
	//
	// [{"Field":"account","Direction":"DESC"}]
	OrderByShrink *string `json:"OrderBy,omitempty" xml:"OrderBy,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The start time of the export task. The time must be in RFC 3339 format.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s CreateAuditLogExportShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAuditLogExportShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateAuditLogExportShrinkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateAuditLogExportShrinkRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *CreateAuditLogExportShrinkRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *CreateAuditLogExportShrinkRequest) GetExportFormat() *string {
	return s.ExportFormat
}

func (s *CreateAuditLogExportShrinkRequest) GetFieldsShrink() *string {
	return s.FieldsShrink
}

func (s *CreateAuditLogExportShrinkRequest) GetFilterShrink() *string {
	return s.FilterShrink
}

func (s *CreateAuditLogExportShrinkRequest) GetOrderByShrink() *string {
	return s.OrderByShrink
}

func (s *CreateAuditLogExportShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateAuditLogExportShrinkRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *CreateAuditLogExportShrinkRequest) SetClientToken(v string) *CreateAuditLogExportShrinkRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateAuditLogExportShrinkRequest) SetDBInstanceId(v string) *CreateAuditLogExportShrinkRequest {
	s.DBInstanceId = &v
	return s
}

func (s *CreateAuditLogExportShrinkRequest) SetEndTime(v string) *CreateAuditLogExportShrinkRequest {
	s.EndTime = &v
	return s
}

func (s *CreateAuditLogExportShrinkRequest) SetExportFormat(v string) *CreateAuditLogExportShrinkRequest {
	s.ExportFormat = &v
	return s
}

func (s *CreateAuditLogExportShrinkRequest) SetFieldsShrink(v string) *CreateAuditLogExportShrinkRequest {
	s.FieldsShrink = &v
	return s
}

func (s *CreateAuditLogExportShrinkRequest) SetFilterShrink(v string) *CreateAuditLogExportShrinkRequest {
	s.FilterShrink = &v
	return s
}

func (s *CreateAuditLogExportShrinkRequest) SetOrderByShrink(v string) *CreateAuditLogExportShrinkRequest {
	s.OrderByShrink = &v
	return s
}

func (s *CreateAuditLogExportShrinkRequest) SetRegionId(v string) *CreateAuditLogExportShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *CreateAuditLogExportShrinkRequest) SetStartTime(v string) *CreateAuditLogExportShrinkRequest {
	s.StartTime = &v
	return s
}

func (s *CreateAuditLogExportShrinkRequest) Validate() error {
	return dara.Validate(s)
}
