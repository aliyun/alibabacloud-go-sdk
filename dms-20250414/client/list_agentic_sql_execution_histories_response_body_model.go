// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgenticSqlExecutionHistoriesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*ListAgenticSqlExecutionHistoriesResponseBodyData) *ListAgenticSqlExecutionHistoriesResponseBody
	GetData() []*ListAgenticSqlExecutionHistoriesResponseBodyData
	SetErrorCode(v string) *ListAgenticSqlExecutionHistoriesResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *ListAgenticSqlExecutionHistoriesResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *ListAgenticSqlExecutionHistoriesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListAgenticSqlExecutionHistoriesResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *ListAgenticSqlExecutionHistoriesResponseBody
	GetTotalCount() *int64
}

type ListAgenticSqlExecutionHistoriesResponseBody struct {
	// The list of SQL execution history.
	Data []*ListAgenticSqlExecutionHistoriesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The error code. This field is empty when the request is successful.
	//
	// example:
	//
	// INVALID_PARAMETER
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message returned when the call fails.
	//
	// example:
	//
	// Invalid endTime format, expected yyyy-MM-dd HH:mm:ss
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 34E01EDD-6A16-4CF0-9541-C644D1BE01AA
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - true: The request is successful.
	//
	// - false: The request fails.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of entries that meet the conditions.
	//
	// example:
	//
	// 1
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListAgenticSqlExecutionHistoriesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAgenticSqlExecutionHistoriesResponseBody) GoString() string {
	return s.String()
}

func (s *ListAgenticSqlExecutionHistoriesResponseBody) GetData() []*ListAgenticSqlExecutionHistoriesResponseBodyData {
	return s.Data
}

func (s *ListAgenticSqlExecutionHistoriesResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListAgenticSqlExecutionHistoriesResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *ListAgenticSqlExecutionHistoriesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAgenticSqlExecutionHistoriesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListAgenticSqlExecutionHistoriesResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListAgenticSqlExecutionHistoriesResponseBody) SetData(v []*ListAgenticSqlExecutionHistoriesResponseBodyData) *ListAgenticSqlExecutionHistoriesResponseBody {
	s.Data = v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBody) SetErrorCode(v string) *ListAgenticSqlExecutionHistoriesResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBody) SetErrorMessage(v string) *ListAgenticSqlExecutionHistoriesResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBody) SetRequestId(v string) *ListAgenticSqlExecutionHistoriesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBody) SetSuccess(v bool) *ListAgenticSqlExecutionHistoriesResponseBody {
	s.Success = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBody) SetTotalCount(v int64) *ListAgenticSqlExecutionHistoriesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAgenticSqlExecutionHistoriesResponseBodyData struct {
	// The ID of the executor. User IDs start with usr_, and agent IDs start with agt_.
	//
	// example:
	//
	// usr_10001
	ActorId *string `json:"ActorId,omitempty" xml:"ActorId,omitempty"`
	// The name of the executor.
	//
	// example:
	//
	// demo-user
	ActorName *string `json:"ActorName,omitempty" xml:"ActorName,omitempty"`
	// The type of the executor. Valid values:
	//
	// - HUMAN: User.
	//
	// - AGENT: Agent.
	//
	// example:
	//
	// HUMAN
	ActorType *string `json:"ActorType,omitempty" xml:"ActorType,omitempty"`
	// The number of affected rows.
	//
	// example:
	//
	// 0
	AffectedRows *int64 `json:"AffectedRows,omitempty" xml:"AffectedRows,omitempty"`
	// The ID of the user to which the agent belongs. The ID starts with usr_.
	//
	// example:
	//
	// usr_10001
	AgentOwnerId *string `json:"AgentOwnerId,omitempty" xml:"AgentOwnerId,omitempty"`
	// The API ID of the data service.
	//
	// example:
	//
	// api-hzkp1dtxxxxxx
	ApiId *string `json:"ApiId,omitempty" xml:"ApiId,omitempty"`
	// The name of the data service API.
	//
	// example:
	//
	// user_test_api
	ApiName *string `json:"ApiName,omitempty" xml:"ApiName,omitempty"`
	// The catalog UUID to which the current execution belongs.
	//
	// example:
	//
	// mc-HZ-OfjcNc2z***
	CatalogUuid *string `json:"CatalogUuid,omitempty" xml:"CatalogUuid,omitempty"`
	// The IP address of the client that initiated the execution, excluding the port number. This field is empty in workflow scenarios or when the IP address is not recorded.
	//
	// example:
	//
	// 203.0.113.10
	ClientIp *string `json:"ClientIp,omitempty" xml:"ClientIp,omitempty"`
	// The execution duration of the SQL statement.
	//
	// example:
	//
	// 12
	Cost *int64 `json:"Cost,omitempty" xml:"Cost,omitempty"`
	// The search name of the database.
	//
	// example:
	//
	// demo_db
	DatabaseSearchName *string `json:"DatabaseSearchName,omitempty" xml:"DatabaseSearchName,omitempty"`
	// The database UUID to which the current execution belongs.
	//
	// example:
	//
	// md-HZ-fp9K7r***
	DatabaseUuid *string `json:"DatabaseUuid,omitempty" xml:"DatabaseUuid,omitempty"`
	// The error message returned when the execution fails.
	//
	// example:
	//
	// syntax error
	Error *string `json:"Error,omitempty" xml:"Error,omitempty"`
	// The actually executed SQL statement.
	//
	// example:
	//
	// SELECT 1
	ExecutedSql *string `json:"ExecutedSql,omitempty" xml:"ExecutedSql,omitempty"`
	// The execution status. Valid values:
	//
	// - SUCCESS: The execution succeeded.
	//
	// - FAILED: The execution failed.
	//
	// - BLOCKED: The execution was blocked or not actually executed.
	//
	// example:
	//
	// SUCCESS
	ExecutionStatus *string `json:"ExecutionStatus,omitempty" xml:"ExecutionStatus,omitempty"`
	// The network type of the client for the current execution. Valid values: public, private, and internal. This field is empty when the network type is not recorded or cannot be identified. It is not inferred from the client IP address.
	//
	// example:
	//
	// public
	NetworkType *string `json:"NetworkType,omitempty" xml:"NetworkType,omitempty"`
	// The original SQL statement.
	//
	// example:
	//
	// SELECT 1
	OriginalSql *string `json:"OriginalSql,omitempty" xml:"OriginalSql,omitempty"`
	// Indicates whether the current SQL statement involves protected objects. Valid values:
	//
	// - true: The statement involves sensitive data.
	//
	// - false: The statement explicitly does not involve sensitive data.
	//
	// An empty value indicates that no authentication snapshot was available at the time or this field was not recorded in the history. Do not treat an empty value as not involving sensitive data. Standard row-level authorization is not considered as involving sensitive data.
	ProtectedObjectInvolved *bool `json:"ProtectedObjectInvolved,omitempty" xml:"ProtectedObjectInvolved,omitempty"`
	// The snapshot of protected objects at the time of the current execution, including sensitive columns and protected rows. This field is empty when the audit has no disposition list. If a list exists but there are no protected objects, the Columns and Rows fields are empty arrays.
	ProtectedObjects *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjects `json:"ProtectedObjects,omitempty" xml:"ProtectedObjects,omitempty" type:"Struct"`
	// The query ID of the current execution.
	//
	// example:
	//
	// trace-10001
	QueryId *string `json:"QueryId,omitempty" xml:"QueryId,omitempty"`
	// The number of returned rows.
	//
	// example:
	//
	// 1
	ReturnedRows *int64 `json:"ReturnedRows,omitempty" xml:"ReturnedRows,omitempty"`
	// The execution scenario. Valid values:
	//
	// - AGENT_QUERY: The agent directly executes the SQL statement.
	//
	// - WORKFLOW_QUERY: The SQL statement is asynchronously executed through a workflow.
	//
	// example:
	//
	// AGENT_QUERY
	Scenario *string `json:"Scenario,omitempty" xml:"Scenario,omitempty"`
	// The SQL type.
	//
	// example:
	//
	// SELECT
	SqlType *string `json:"SqlType,omitempty" xml:"SqlType,omitempty"`
	// The execution start time. Format: yyyy-MM-dd HH:mm:ss.
	//
	// example:
	//
	// 2026-01-01 00:00:00
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The workflow ID. This field may be empty in non-workflow scenarios.
	//
	// example:
	//
	// wf-10001
	WorkflowId *string `json:"WorkflowId,omitempty" xml:"WorkflowId,omitempty"`
}

func (s ListAgenticSqlExecutionHistoriesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListAgenticSqlExecutionHistoriesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) GetActorId() *string {
	return s.ActorId
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) GetActorName() *string {
	return s.ActorName
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) GetActorType() *string {
	return s.ActorType
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) GetAffectedRows() *int64 {
	return s.AffectedRows
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) GetAgentOwnerId() *string {
	return s.AgentOwnerId
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) GetApiId() *string {
	return s.ApiId
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) GetApiName() *string {
	return s.ApiName
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) GetCatalogUuid() *string {
	return s.CatalogUuid
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) GetClientIp() *string {
	return s.ClientIp
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) GetCost() *int64 {
	return s.Cost
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) GetDatabaseSearchName() *string {
	return s.DatabaseSearchName
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) GetDatabaseUuid() *string {
	return s.DatabaseUuid
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) GetError() *string {
	return s.Error
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) GetExecutedSql() *string {
	return s.ExecutedSql
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) GetExecutionStatus() *string {
	return s.ExecutionStatus
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) GetNetworkType() *string {
	return s.NetworkType
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) GetOriginalSql() *string {
	return s.OriginalSql
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) GetProtectedObjectInvolved() *bool {
	return s.ProtectedObjectInvolved
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) GetProtectedObjects() *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjects {
	return s.ProtectedObjects
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) GetQueryId() *string {
	return s.QueryId
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) GetReturnedRows() *int64 {
	return s.ReturnedRows
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) GetScenario() *string {
	return s.Scenario
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) GetSqlType() *string {
	return s.SqlType
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) GetStartTime() *string {
	return s.StartTime
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) GetWorkflowId() *string {
	return s.WorkflowId
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) SetActorId(v string) *ListAgenticSqlExecutionHistoriesResponseBodyData {
	s.ActorId = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) SetActorName(v string) *ListAgenticSqlExecutionHistoriesResponseBodyData {
	s.ActorName = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) SetActorType(v string) *ListAgenticSqlExecutionHistoriesResponseBodyData {
	s.ActorType = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) SetAffectedRows(v int64) *ListAgenticSqlExecutionHistoriesResponseBodyData {
	s.AffectedRows = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) SetAgentOwnerId(v string) *ListAgenticSqlExecutionHistoriesResponseBodyData {
	s.AgentOwnerId = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) SetApiId(v string) *ListAgenticSqlExecutionHistoriesResponseBodyData {
	s.ApiId = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) SetApiName(v string) *ListAgenticSqlExecutionHistoriesResponseBodyData {
	s.ApiName = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) SetCatalogUuid(v string) *ListAgenticSqlExecutionHistoriesResponseBodyData {
	s.CatalogUuid = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) SetClientIp(v string) *ListAgenticSqlExecutionHistoriesResponseBodyData {
	s.ClientIp = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) SetCost(v int64) *ListAgenticSqlExecutionHistoriesResponseBodyData {
	s.Cost = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) SetDatabaseSearchName(v string) *ListAgenticSqlExecutionHistoriesResponseBodyData {
	s.DatabaseSearchName = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) SetDatabaseUuid(v string) *ListAgenticSqlExecutionHistoriesResponseBodyData {
	s.DatabaseUuid = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) SetError(v string) *ListAgenticSqlExecutionHistoriesResponseBodyData {
	s.Error = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) SetExecutedSql(v string) *ListAgenticSqlExecutionHistoriesResponseBodyData {
	s.ExecutedSql = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) SetExecutionStatus(v string) *ListAgenticSqlExecutionHistoriesResponseBodyData {
	s.ExecutionStatus = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) SetNetworkType(v string) *ListAgenticSqlExecutionHistoriesResponseBodyData {
	s.NetworkType = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) SetOriginalSql(v string) *ListAgenticSqlExecutionHistoriesResponseBodyData {
	s.OriginalSql = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) SetProtectedObjectInvolved(v bool) *ListAgenticSqlExecutionHistoriesResponseBodyData {
	s.ProtectedObjectInvolved = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) SetProtectedObjects(v *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjects) *ListAgenticSqlExecutionHistoriesResponseBodyData {
	s.ProtectedObjects = v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) SetQueryId(v string) *ListAgenticSqlExecutionHistoriesResponseBodyData {
	s.QueryId = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) SetReturnedRows(v int64) *ListAgenticSqlExecutionHistoriesResponseBodyData {
	s.ReturnedRows = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) SetScenario(v string) *ListAgenticSqlExecutionHistoriesResponseBodyData {
	s.Scenario = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) SetSqlType(v string) *ListAgenticSqlExecutionHistoriesResponseBodyData {
	s.SqlType = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) SetStartTime(v string) *ListAgenticSqlExecutionHistoriesResponseBodyData {
	s.StartTime = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) SetWorkflowId(v string) *ListAgenticSqlExecutionHistoriesResponseBodyData {
	s.WorkflowId = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyData) Validate() error {
	if s.ProtectedObjects != nil {
		if err := s.ProtectedObjects.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjects struct {
	// The snapshot of sensitive columns referenced by the current SQL statement. If AppliedMaskAlgoId is sys_none, it indicates that the statement involved sensitive data but was returned in plaintext based on the authorization at that time.
	Columns []*ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns `json:"Columns,omitempty" xml:"Columns,omitempty" type:"Repeated"`
	// The snapshot of protected rows hit by the current SQL statement. This list includes only protected rows with rule IDs. Standard row-level authorization is not included in this list.
	Rows []*ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows `json:"Rows,omitempty" xml:"Rows,omitempty" type:"Repeated"`
}

func (s ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjects) String() string {
	return dara.Prettify(s)
}

func (s ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjects) GoString() string {
	return s.String()
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjects) GetColumns() []*ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	return s.Columns
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjects) GetRows() []*ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows {
	return s.Rows
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjects) SetColumns(v []*ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjects {
	s.Columns = v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjects) SetRows(v []*ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjects {
	s.Rows = v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjects) Validate() error {
	if s.Columns != nil {
		for _, item := range s.Columns {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Rows != nil {
		for _, item := range s.Rows {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns struct {
	// The ID of the masking algorithm that took effect at that time. A value of sys_none indicates that plaintext was returned.
	//
	// example:
	//
	// sys_none
	AppliedMaskAlgoId *string `json:"AppliedMaskAlgoId,omitempty" xml:"AppliedMaskAlgoId,omitempty"`
	// The name of the masking algorithm that took effect at that time.
	//
	// example:
	//
	// Plaintext
	AppliedMaskAlgoName *string `json:"AppliedMaskAlgoName,omitempty" xml:"AppliedMaskAlgoName,omitempty"`
	// The parameters of the masking algorithm that took effect at that time. The algorithm name and parameters reflect the values at the time of execution. Subsequent changes to the dictionary do not affect the historical display.
	//
	// example:
	//
	// {"maskStr":"******"}
	AppliedMaskFuncParams map[string]interface{} `json:"AppliedMaskFuncParams,omitempty" xml:"AppliedMaskFuncParams,omitempty"`
	// The masking timing that took effect at that time. Valid values:
	//
	// - PRE_QUERY: The source did not return plaintext.
	//
	// - POST_QUERY: Masking was applied after the data was loaded into memory.
	//
	// - PLAINTEXT: Plaintext was returned.
	//
	// example:
	//
	// PLAINTEXT
	AppliedMode *string `json:"AppliedMode,omitempty" xml:"AppliedMode,omitempty"`
	// The reason why the current masking algorithm took effect, such as UNAUTHORIZED_BASELINE or READ_GRANT_OVERRIDE. An empty value indicates that read permissions were not evaluated during the current execution, which does not mean that the principal has no permissions.
	//
	// example:
	//
	// READ_GRANT_OVERRIDE
	AppliedReason *string `json:"AppliedReason,omitempty" xml:"AppliedReason,omitempty"`
	// The catalog UUID to which the sensitive column belongs.
	//
	// example:
	//
	// mc-HZ-OfjcNc2z***
	CatalogUuid *string `json:"CatalogUuid,omitempty" xml:"CatalogUuid,omitempty"`
	// The name of the sensitive column.
	//
	// example:
	//
	// phone
	ColumnName *string `json:"ColumnName,omitempty" xml:"ColumnName,omitempty"`
	// The database UUID to which the sensitive column belongs.
	//
	// example:
	//
	// md-HZ-fp9K7r***
	DatabaseUuid *string `json:"DatabaseUuid,omitempty" xml:"DatabaseUuid,omitempty"`
	// Indicates whether the current principal has write permissions on the protected column. A value of true or false indicates that the permission was evaluated during the current execution. An empty value indicates that the permission was not evaluated, such as in SELECT statements where write permissions are not checked.
	HasWritePermission *bool `json:"HasWritePermission,omitempty" xml:"HasWritePermission,omitempty"`
	// The name of the table to which the sensitive column belongs.
	//
	// example:
	//
	// users
	TableName *string `json:"TableName,omitempty" xml:"TableName,omitempty"`
	// The ID of the default masking algorithm applied when column read authorization is not granted. The configuration at that time is retained even if the authorization is overridden to plaintext.
	//
	// example:
	//
	// sys_full_mask
	UnauthorizedMaskAlgoId *string `json:"UnauthorizedMaskAlgoId,omitempty" xml:"UnauthorizedMaskAlgoId,omitempty"`
	// The name of the default masking algorithm applied when column read authorization is not granted.
	//
	// example:
	//
	// Full masking
	UnauthorizedMaskAlgoName *string `json:"UnauthorizedMaskAlgoName,omitempty" xml:"UnauthorizedMaskAlgoName,omitempty"`
}

func (s ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) String() string {
	return dara.Prettify(s)
}

func (s ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GoString() string {
	return s.String()
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GetAppliedMaskAlgoId() *string {
	return s.AppliedMaskAlgoId
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GetAppliedMaskAlgoName() *string {
	return s.AppliedMaskAlgoName
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GetAppliedMaskFuncParams() map[string]interface{} {
	return s.AppliedMaskFuncParams
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GetAppliedMode() *string {
	return s.AppliedMode
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GetAppliedReason() *string {
	return s.AppliedReason
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GetCatalogUuid() *string {
	return s.CatalogUuid
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GetColumnName() *string {
	return s.ColumnName
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GetDatabaseUuid() *string {
	return s.DatabaseUuid
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GetHasWritePermission() *bool {
	return s.HasWritePermission
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GetTableName() *string {
	return s.TableName
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GetUnauthorizedMaskAlgoId() *string {
	return s.UnauthorizedMaskAlgoId
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GetUnauthorizedMaskAlgoName() *string {
	return s.UnauthorizedMaskAlgoName
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) SetAppliedMaskAlgoId(v string) *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	s.AppliedMaskAlgoId = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) SetAppliedMaskAlgoName(v string) *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	s.AppliedMaskAlgoName = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) SetAppliedMaskFuncParams(v map[string]interface{}) *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	s.AppliedMaskFuncParams = v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) SetAppliedMode(v string) *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	s.AppliedMode = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) SetAppliedReason(v string) *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	s.AppliedReason = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) SetCatalogUuid(v string) *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	s.CatalogUuid = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) SetColumnName(v string) *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	s.ColumnName = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) SetDatabaseUuid(v string) *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	s.DatabaseUuid = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) SetHasWritePermission(v bool) *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	s.HasWritePermission = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) SetTableName(v string) *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	s.TableName = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) SetUnauthorizedMaskAlgoId(v string) *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	s.UnauthorizedMaskAlgoId = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) SetUnauthorizedMaskAlgoName(v string) *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	s.UnauthorizedMaskAlgoName = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) Validate() error {
	return dara.Validate(s)
}

type ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows struct {
	// The catalog UUID to which the protected row belongs.
	//
	// example:
	//
	// mc-HZ-OfjcNc2z***
	CatalogUuid *string `json:"CatalogUuid,omitempty" xml:"CatalogUuid,omitempty"`
	// The name of the database to which the protected row belongs.
	//
	// example:
	//
	// user_db
	Database *string `json:"Database,omitempty" xml:"Database,omitempty"`
	// The database UUID to which the protected row belongs.
	//
	// example:
	//
	// md-HZ-fp9K7r***
	DatabaseUuid *string `json:"DatabaseUuid,omitempty" xml:"DatabaseUuid,omitempty"`
	// Indicates whether the filter condition of this rule was injected during the current execution. A value of false indicates that the row was under control but the visitor was fully granted access.
	FilterApplied *bool `json:"FilterApplied,omitempty" xml:"FilterApplied,omitempty"`
	// The filter predicate injected by this rule at that time. This field is empty when access is fully granted, denied, or obligations are not executed. It does not include standard row-level authorization predicates and does not use the final predicate after table-level merging.
	//
	// example:
	//
	// name <> \"demo\"
	InjectedPredicate *string `json:"InjectedPredicate,omitempty" xml:"InjectedPredicate,omitempty"`
	// The rule matching type, such as CONDITION or DIMENSION.
	//
	// example:
	//
	// CONDITION
	MatchType *string `json:"MatchType,omitempty" xml:"MatchType,omitempty"`
	// The row permission evaluation result of the current execution. For CONDITION, the value is FULL or NONE. For DIMENSION, the value is FULL, PARTIAL, or NONE. An empty value indicates that the permission was not evaluated.
	//
	// example:
	//
	// NONE
	PermissionStatus *string `json:"PermissionStatus,omitempty" xml:"PermissionStatus,omitempty"`
	// The ID of the protected row rule.
	//
	// example:
	//
	// rule-1
	RowRuleId *string `json:"RowRuleId,omitempty" xml:"RowRuleId,omitempty"`
	// The name of the protected row rule.
	//
	// example:
	//
	// name-scope
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
	// The name of the table to which the protected row belongs.
	//
	// example:
	//
	// users
	TableName *string `json:"TableName,omitempty" xml:"TableName,omitempty"`
	// The original rule configuration at the time of authentication. For CONDITION, it is the protection condition. For DIMENSION, it is an array of dimension columns. This is independent of whether the filter was injected. Standard row-level authorization does not have this configuration.
	//
	// example:
	//
	// name <> \"demo\"
	UnAuthorizedPredicate *string `json:"UnAuthorizedPredicate,omitempty" xml:"UnAuthorizedPredicate,omitempty"`
}

func (s ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) String() string {
	return dara.Prettify(s)
}

func (s ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) GoString() string {
	return s.String()
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) GetCatalogUuid() *string {
	return s.CatalogUuid
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) GetDatabase() *string {
	return s.Database
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) GetDatabaseUuid() *string {
	return s.DatabaseUuid
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) GetFilterApplied() *bool {
	return s.FilterApplied
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) GetInjectedPredicate() *string {
	return s.InjectedPredicate
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) GetMatchType() *string {
	return s.MatchType
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) GetPermissionStatus() *string {
	return s.PermissionStatus
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) GetRowRuleId() *string {
	return s.RowRuleId
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) GetRuleName() *string {
	return s.RuleName
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) GetTableName() *string {
	return s.TableName
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) GetUnAuthorizedPredicate() *string {
	return s.UnAuthorizedPredicate
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) SetCatalogUuid(v string) *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows {
	s.CatalogUuid = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) SetDatabase(v string) *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows {
	s.Database = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) SetDatabaseUuid(v string) *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows {
	s.DatabaseUuid = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) SetFilterApplied(v bool) *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows {
	s.FilterApplied = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) SetInjectedPredicate(v string) *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows {
	s.InjectedPredicate = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) SetMatchType(v string) *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows {
	s.MatchType = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) SetPermissionStatus(v string) *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows {
	s.PermissionStatus = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) SetRowRuleId(v string) *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows {
	s.RowRuleId = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) SetRuleName(v string) *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows {
	s.RuleName = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) SetTableName(v string) *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows {
	s.TableName = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) SetUnAuthorizedPredicate(v string) *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows {
	s.UnAuthorizedPredicate = &v
	return s
}

func (s *ListAgenticSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) Validate() error {
	return dara.Validate(s)
}
