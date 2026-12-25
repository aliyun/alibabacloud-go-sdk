// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSQLExecAuditLogRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v string) *ListSQLExecAuditLogRequest
	GetEndTime() *string
	SetExecState(v string) *ListSQLExecAuditLogRequest
	GetExecState() *string
	SetOpUserName(v string) *ListSQLExecAuditLogRequest
	GetOpUserName() *string
	SetPageNumber(v int32) *ListSQLExecAuditLogRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListSQLExecAuditLogRequest
	GetPageSize() *int32
	SetSearchName(v string) *ListSQLExecAuditLogRequest
	GetSearchName() *string
	SetSqlType(v string) *ListSQLExecAuditLogRequest
	GetSqlType() *string
	SetStartTime(v string) *ListSQLExecAuditLogRequest
	GetStartTime() *string
	SetTid(v int64) *ListSQLExecAuditLogRequest
	GetTid() *int64
}

type ListSQLExecAuditLogRequest struct {
	// The end time of the operation.
	//
	// > You can enter a fuzzy end time. The time format is YYYY-MM-DD hh:mm:ss. Keep the interval between the start time and the end time within one day to facilitate paginated retrieval and improve efficiency.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2021-11-08 11:00:00
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The execution status. Valid values:
	//
	// - **-1**: Execution failed.
	//
	// - **0**: Not executed.
	//
	// - **2**: Executing.
	//
	// - **-2**: Canceled.
	//
	// - **1**: Execution succeeded.
	//
	// example:
	//
	// 1
	ExecState *string `json:"ExecState,omitempty" xml:"ExecState,omitempty"`
	// The nickname of the operator.
	//
	// example:
	//
	// test_OpUserName
	OpUserName *string `json:"OpUserName,omitempty" xml:"OpUserName,omitempty"`
	// The starting page number. Enter a valid page number. If the page number exceeds the total number of pages, the total number of records may not be 0, but the operation audit log list may be empty.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Maximum value: 100.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The search name.
	//
	// > You can enter a database name as the search name. For instance-level SQL operations, you can enter an instance name.
	//
	// example:
	//
	// test_SearchName
	SearchName *string `json:"SearchName,omitempty" xml:"SearchName,omitempty"`
	// The SQL type. Valid values for common SQL types:
	//
	// - **SELECT**: Query.
	//
	// - **INSERT**: Insert.
	//
	// - **DELETE**: Delete.
	//
	// - **CREATE_TABLE**: Create a table.
	//
	// > You can view more SQL type values in **Operation Audit*	- > **SQL Type*	- at the top of the console page.
	//
	// example:
	//
	// SELECT
	SqlType *string `json:"SqlType,omitempty" xml:"SqlType,omitempty"`
	// The start time of the operation.
	//
	// > You can enter a fuzzy start time. The time format is YYYY-MM-DD hh:mm:ss.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2021-11-08 11:04:00
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The tenant ID. You can call the [GetUserActiveTenant](https://help.aliyun.com/document_detail/198073.html) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 3***
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
}

func (s ListSQLExecAuditLogRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSQLExecAuditLogRequest) GoString() string {
	return s.String()
}

func (s *ListSQLExecAuditLogRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *ListSQLExecAuditLogRequest) GetExecState() *string {
	return s.ExecState
}

func (s *ListSQLExecAuditLogRequest) GetOpUserName() *string {
	return s.OpUserName
}

func (s *ListSQLExecAuditLogRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListSQLExecAuditLogRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListSQLExecAuditLogRequest) GetSearchName() *string {
	return s.SearchName
}

func (s *ListSQLExecAuditLogRequest) GetSqlType() *string {
	return s.SqlType
}

func (s *ListSQLExecAuditLogRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *ListSQLExecAuditLogRequest) GetTid() *int64 {
	return s.Tid
}

func (s *ListSQLExecAuditLogRequest) SetEndTime(v string) *ListSQLExecAuditLogRequest {
	s.EndTime = &v
	return s
}

func (s *ListSQLExecAuditLogRequest) SetExecState(v string) *ListSQLExecAuditLogRequest {
	s.ExecState = &v
	return s
}

func (s *ListSQLExecAuditLogRequest) SetOpUserName(v string) *ListSQLExecAuditLogRequest {
	s.OpUserName = &v
	return s
}

func (s *ListSQLExecAuditLogRequest) SetPageNumber(v int32) *ListSQLExecAuditLogRequest {
	s.PageNumber = &v
	return s
}

func (s *ListSQLExecAuditLogRequest) SetPageSize(v int32) *ListSQLExecAuditLogRequest {
	s.PageSize = &v
	return s
}

func (s *ListSQLExecAuditLogRequest) SetSearchName(v string) *ListSQLExecAuditLogRequest {
	s.SearchName = &v
	return s
}

func (s *ListSQLExecAuditLogRequest) SetSqlType(v string) *ListSQLExecAuditLogRequest {
	s.SqlType = &v
	return s
}

func (s *ListSQLExecAuditLogRequest) SetStartTime(v string) *ListSQLExecAuditLogRequest {
	s.StartTime = &v
	return s
}

func (s *ListSQLExecAuditLogRequest) SetTid(v int64) *ListSQLExecAuditLogRequest {
	s.Tid = &v
	return s
}

func (s *ListSQLExecAuditLogRequest) Validate() error {
	return dara.Validate(s)
}
