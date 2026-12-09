// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryColumnarLogSSERequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceName(v string) *QueryColumnarLogSSERequest
	GetDBInstanceName() *string
	SetMaxResultRows(v int64) *QueryColumnarLogSSERequest
	GetMaxResultRows() *int64
	SetRegionId(v string) *QueryColumnarLogSSERequest
	GetRegionId() *string
	SetSQL(v string) *QueryColumnarLogSSERequest
	GetSQL() *string
}

type QueryColumnarLogSSERequest struct {
	// The ID of the PolarDB-X instance for which you want to query the column store audit logs.
	//
	// This parameter is required.
	//
	// example:
	//
	// pxc-********
	DBInstanceName *string `json:"DBInstanceName,omitempty" xml:"DBInstanceName,omitempty"`
	// The maximum number of result rows to return for this request. Valid values: 1 to 10000. If this parameter is not specified, the SQL statement submitted by the caller is not additionally restricted, but it is still subject to the server-side Server-Sent Events (SSE) limit of 10,000 rows and the top-level LIMIT clause in the SQL statement.
	//
	// example:
	//
	// 1000
	MaxResultRows *int64 `json:"MaxResultRows,omitempty" xml:"MaxResultRows,omitempty"`
	// The region ID. It must be the same as the region where the SQLQuery service is deployed.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The read-only query statement to be executed. Only a single MySQL SELECT statement is supported. The queried table must be fully qualified in the polardbx_sls.<table_name> format. Only the following tables are supported: polardbx_sls.polardbx_log (kernel logs), polardbx_sls.slow_detail_log (slow query logs), polardbx_sls.slow_trans_log (slow transaction logs), and polardbx_sls.sql_audit_log (audit logs). Multi-statements, write operations, locks, user variables, dynamic placeholders, and reserved hints are not supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// SELECT 	- FROM polardbx_sls.sql_audit_log LIMIT 100
	SQL *string `json:"SQL,omitempty" xml:"SQL,omitempty"`
}

func (s QueryColumnarLogSSERequest) String() string {
	return dara.Prettify(s)
}

func (s QueryColumnarLogSSERequest) GoString() string {
	return s.String()
}

func (s *QueryColumnarLogSSERequest) GetDBInstanceName() *string {
	return s.DBInstanceName
}

func (s *QueryColumnarLogSSERequest) GetMaxResultRows() *int64 {
	return s.MaxResultRows
}

func (s *QueryColumnarLogSSERequest) GetRegionId() *string {
	return s.RegionId
}

func (s *QueryColumnarLogSSERequest) GetSQL() *string {
	return s.SQL
}

func (s *QueryColumnarLogSSERequest) SetDBInstanceName(v string) *QueryColumnarLogSSERequest {
	s.DBInstanceName = &v
	return s
}

func (s *QueryColumnarLogSSERequest) SetMaxResultRows(v int64) *QueryColumnarLogSSERequest {
	s.MaxResultRows = &v
	return s
}

func (s *QueryColumnarLogSSERequest) SetRegionId(v string) *QueryColumnarLogSSERequest {
	s.RegionId = &v
	return s
}

func (s *QueryColumnarLogSSERequest) SetSQL(v string) *QueryColumnarLogSSERequest {
	s.SQL = &v
	return s
}

func (s *QueryColumnarLogSSERequest) Validate() error {
	return dara.Validate(s)
}
