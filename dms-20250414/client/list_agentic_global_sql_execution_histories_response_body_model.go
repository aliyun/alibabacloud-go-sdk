// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgenticGlobalSqlExecutionHistoriesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) *ListAgenticGlobalSqlExecutionHistoriesResponseBody
	GetData() []*ListAgenticGlobalSqlExecutionHistoriesResponseBodyData
	SetErrorCode(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListAgenticGlobalSqlExecutionHistoriesResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *ListAgenticGlobalSqlExecutionHistoriesResponseBody
	GetTotalCount() *int64
}

type ListAgenticGlobalSqlExecutionHistoriesResponseBody struct {
	// The list of SQL execution history.
	Data []*ListAgenticGlobalSqlExecutionHistoriesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The error code. This parameter is empty when the request is successful.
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

func (s ListAgenticGlobalSqlExecutionHistoriesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAgenticGlobalSqlExecutionHistoriesResponseBody) GoString() string {
	return s.String()
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBody) GetData() []*ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	return s.Data
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBody) SetData(v []*ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) *ListAgenticGlobalSqlExecutionHistoriesResponseBody {
	s.Data = v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBody) SetErrorCode(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBody) SetErrorMessage(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBody) SetRequestId(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBody) SetSuccess(v bool) *ListAgenticGlobalSqlExecutionHistoriesResponseBody {
	s.Success = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBody) SetTotalCount(v int64) *ListAgenticGlobalSqlExecutionHistoriesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBody) Validate() error {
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

type ListAgenticGlobalSqlExecutionHistoriesResponseBodyData struct {
	// The ID of the actor. A user ID starts with usr_, and an agent ID starts with agt_.
	//
	// example:
	//
	// usr_10001
	ActorId *string `json:"ActorId,omitempty" xml:"ActorId,omitempty"`
	// The name of the actor.
	//
	// example:
	//
	// demo-user
	ActorName *string `json:"ActorName,omitempty" xml:"ActorName,omitempty"`
	// The type of the actor. Valid values:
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
	// The IP address of the client that initiates the execution, excluding the port. This parameter is empty in workflow scenarios or when it is not recorded.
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
	// The network type of the client for the current execution. Valid values: public, private, and internal. This parameter is empty when it is not recorded or cannot be identified. It is not inferred based on the client IP address.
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
	// If this parameter is empty, it indicates that no authentication snapshot was available at the time or this field was not recorded in the history. An empty value cannot be considered as not involving sensitive data. Regular row-level authorization is not considered as involving sensitive data.
	ProtectedObjectInvolved *bool `json:"ProtectedObjectInvolved,omitempty" xml:"ProtectedObjectInvolved,omitempty"`
	// The snapshot of protected objects at the time of the current execution, including sensitive columns and protected rows. This parameter is empty when no disposal list is available for auditing. If a list is available but no protected objects exist, Columns and Rows are empty arrays.
	ProtectedObjects *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjects `json:"ProtectedObjects,omitempty" xml:"ProtectedObjects,omitempty" type:"Struct"`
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
	// The start time of the execution. Format: yyyy-MM-dd HH:mm:ss.
	//
	// example:
	//
	// 2026-01-01 00:00:00
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The workflow ID. This parameter may be empty in non-workflow scenarios.
	//
	// example:
	//
	// wf-10001
	WorkflowId *string `json:"WorkflowId,omitempty" xml:"WorkflowId,omitempty"`
}

func (s ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GetActorId() *string {
	return s.ActorId
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GetActorName() *string {
	return s.ActorName
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GetActorType() *string {
	return s.ActorType
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GetAffectedRows() *int64 {
	return s.AffectedRows
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GetAgentOwnerId() *string {
	return s.AgentOwnerId
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GetApiId() *string {
	return s.ApiId
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GetApiName() *string {
	return s.ApiName
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GetCatalogUuid() *string {
	return s.CatalogUuid
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GetClientIp() *string {
	return s.ClientIp
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GetCost() *int64 {
	return s.Cost
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GetDatabaseSearchName() *string {
	return s.DatabaseSearchName
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GetDatabaseUuid() *string {
	return s.DatabaseUuid
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GetError() *string {
	return s.Error
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GetExecutedSql() *string {
	return s.ExecutedSql
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GetExecutionStatus() *string {
	return s.ExecutionStatus
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GetNetworkType() *string {
	return s.NetworkType
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GetOriginalSql() *string {
	return s.OriginalSql
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GetProtectedObjectInvolved() *bool {
	return s.ProtectedObjectInvolved
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GetProtectedObjects() *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjects {
	return s.ProtectedObjects
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GetQueryId() *string {
	return s.QueryId
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GetReturnedRows() *int64 {
	return s.ReturnedRows
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GetScenario() *string {
	return s.Scenario
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GetSqlType() *string {
	return s.SqlType
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GetStartTime() *string {
	return s.StartTime
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) GetWorkflowId() *string {
	return s.WorkflowId
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) SetActorId(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	s.ActorId = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) SetActorName(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	s.ActorName = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) SetActorType(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	s.ActorType = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) SetAffectedRows(v int64) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	s.AffectedRows = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) SetAgentOwnerId(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	s.AgentOwnerId = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) SetApiId(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	s.ApiId = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) SetApiName(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	s.ApiName = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) SetCatalogUuid(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	s.CatalogUuid = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) SetClientIp(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	s.ClientIp = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) SetCost(v int64) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	s.Cost = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) SetDatabaseSearchName(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	s.DatabaseSearchName = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) SetDatabaseUuid(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	s.DatabaseUuid = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) SetError(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	s.Error = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) SetExecutedSql(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	s.ExecutedSql = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) SetExecutionStatus(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	s.ExecutionStatus = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) SetNetworkType(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	s.NetworkType = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) SetOriginalSql(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	s.OriginalSql = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) SetProtectedObjectInvolved(v bool) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	s.ProtectedObjectInvolved = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) SetProtectedObjects(v *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjects) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	s.ProtectedObjects = v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) SetQueryId(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	s.QueryId = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) SetReturnedRows(v int64) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	s.ReturnedRows = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) SetScenario(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	s.Scenario = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) SetSqlType(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	s.SqlType = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) SetStartTime(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	s.StartTime = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) SetWorkflowId(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData {
	s.WorkflowId = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyData) Validate() error {
	if s.ProtectedObjects != nil {
		if err := s.ProtectedObjects.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjects struct {
	// The snapshot of sensitive columns referenced by the current SQL statement. If AppliedMaskAlgoId is sys_none, it indicates that the statement involves sensitive data but was returned in plaintext based on the authorization at the time.
	Columns []*ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns `json:"Columns,omitempty" xml:"Columns,omitempty" type:"Repeated"`
	// The snapshot of protected rows hit by the current SQL statement. This list includes only protected rows with rule IDs. Regular row-level authorization is not included in this list.
	Rows []*ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows `json:"Rows,omitempty" xml:"Rows,omitempty" type:"Repeated"`
}

func (s ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjects) String() string {
	return dara.Prettify(s)
}

func (s ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjects) GoString() string {
	return s.String()
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjects) GetColumns() []*ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	return s.Columns
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjects) GetRows() []*ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows {
	return s.Rows
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjects) SetColumns(v []*ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjects {
	s.Columns = v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjects) SetRows(v []*ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjects {
	s.Rows = v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjects) Validate() error {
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

type ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns struct {
	// The ID of the masking algorithm that took effect at the time. A value of sys_none indicates that plaintext was returned.
	//
	// example:
	//
	// sys_none
	AppliedMaskAlgoId *string `json:"AppliedMaskAlgoId,omitempty" xml:"AppliedMaskAlgoId,omitempty"`
	// The name of the masking algorithm that took effect at the time.
	//
	// example:
	//
	// Plaintext
	AppliedMaskAlgoName *string `json:"AppliedMaskAlgoName,omitempty" xml:"AppliedMaskAlgoName,omitempty"`
	// The parameters of the masking algorithm that took effect at the time. The algorithm name and parameters use the values at the time of execution. Subsequent changes to the dictionary do not affect the historical display.
	//
	// example:
	//
	// {"maskStr":"******"}
	AppliedMaskFuncParams map[string]interface{} `json:"AppliedMaskFuncParams,omitempty" xml:"AppliedMaskFuncParams,omitempty"`
	// The masking timing that took effect at the time. Valid values:
	//
	// - PRE_QUERY: The source did not return plaintext.
	//
	// - POST_QUERY: Masking was performed after the data was loaded into memory.
	//
	// - PLAINTEXT: Plaintext was returned.
	//
	// example:
	//
	// PLAINTEXT
	AppliedMode *string `json:"AppliedMode,omitempty" xml:"AppliedMode,omitempty"`
	// The reason why the current masking algorithm took effect, such as UNAUTHORIZED_BASELINE or READ_GRANT_OVERRIDE. An empty value indicates that read permissions were not evaluated for the current execution, which does not mean that no permissions were granted.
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
	// Indicates whether the current principal has write permissions on the protected column. A value of true or false indicates that the permission was evaluated for the current execution. An empty value indicates that the permission was not evaluated, such as SELECT statements that do not check write permissions.
	HasWritePermission *bool `json:"HasWritePermission,omitempty" xml:"HasWritePermission,omitempty"`
	// The name of the table to which the sensitive column belongs.
	//
	// example:
	//
	// users
	TableName *string `json:"TableName,omitempty" xml:"TableName,omitempty"`
	// The ID of the default masking algorithm when column read authorization is not granted. The configuration at the time is retained even if the authorization is overridden to plaintext.
	//
	// example:
	//
	// sys_full_mask
	UnauthorizedMaskAlgoId *string `json:"UnauthorizedMaskAlgoId,omitempty" xml:"UnauthorizedMaskAlgoId,omitempty"`
	// The name of the default masking algorithm when column read authorization is not granted.
	//
	// example:
	//
	// Full masking
	UnauthorizedMaskAlgoName *string `json:"UnauthorizedMaskAlgoName,omitempty" xml:"UnauthorizedMaskAlgoName,omitempty"`
}

func (s ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) String() string {
	return dara.Prettify(s)
}

func (s ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GoString() string {
	return s.String()
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GetAppliedMaskAlgoId() *string {
	return s.AppliedMaskAlgoId
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GetAppliedMaskAlgoName() *string {
	return s.AppliedMaskAlgoName
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GetAppliedMaskFuncParams() map[string]interface{} {
	return s.AppliedMaskFuncParams
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GetAppliedMode() *string {
	return s.AppliedMode
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GetAppliedReason() *string {
	return s.AppliedReason
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GetCatalogUuid() *string {
	return s.CatalogUuid
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GetColumnName() *string {
	return s.ColumnName
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GetDatabaseUuid() *string {
	return s.DatabaseUuid
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GetHasWritePermission() *bool {
	return s.HasWritePermission
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GetTableName() *string {
	return s.TableName
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GetUnauthorizedMaskAlgoId() *string {
	return s.UnauthorizedMaskAlgoId
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) GetUnauthorizedMaskAlgoName() *string {
	return s.UnauthorizedMaskAlgoName
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) SetAppliedMaskAlgoId(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	s.AppliedMaskAlgoId = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) SetAppliedMaskAlgoName(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	s.AppliedMaskAlgoName = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) SetAppliedMaskFuncParams(v map[string]interface{}) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	s.AppliedMaskFuncParams = v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) SetAppliedMode(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	s.AppliedMode = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) SetAppliedReason(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	s.AppliedReason = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) SetCatalogUuid(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	s.CatalogUuid = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) SetColumnName(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	s.ColumnName = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) SetDatabaseUuid(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	s.DatabaseUuid = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) SetHasWritePermission(v bool) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	s.HasWritePermission = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) SetTableName(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	s.TableName = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) SetUnauthorizedMaskAlgoId(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	s.UnauthorizedMaskAlgoId = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) SetUnauthorizedMaskAlgoName(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns {
	s.UnauthorizedMaskAlgoName = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsColumns) Validate() error {
	return dara.Validate(s)
}

type ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows struct {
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
	// Indicates whether the filter condition of the rule was injected for the current execution. A value of false indicates that the row was under control but the visitor was fully granted access.
	FilterApplied *bool `json:"FilterApplied,omitempty" xml:"FilterApplied,omitempty"`
	// The filter predicate injected by the rule at the time. This parameter is empty when access is fully granted, denied, or obligations are not executed. It does not include regular row-level authorization predicates and does not use the final predicate after table-level merging.
	//
	// example:
	//
	// name <> \"demo\"
	InjectedPredicate *string `json:"InjectedPredicate,omitempty" xml:"InjectedPredicate,omitempty"`
	// The rule match type, such as CONDITION or DIMENSION.
	//
	// example:
	//
	// CONDITION
	MatchType *string `json:"MatchType,omitempty" xml:"MatchType,omitempty"`
	// The row permission evaluation result for the current execution. For CONDITION, the value is FULL or NONE. For DIMENSION, the value is FULL, PARTIAL, or NONE. An empty value indicates that the permission was not evaluated.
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
	// The original rule configuration at the time of authentication. For CONDITION, it is the protection condition. For DIMENSION, it is an array of dimension columns. This is independent of whether the filter was injected. Regular row-level authorization does not have this configuration.
	//
	// example:
	//
	// name <> \"demo\"
	UnAuthorizedPredicate *string `json:"UnAuthorizedPredicate,omitempty" xml:"UnAuthorizedPredicate,omitempty"`
}

func (s ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) String() string {
	return dara.Prettify(s)
}

func (s ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) GoString() string {
	return s.String()
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) GetCatalogUuid() *string {
	return s.CatalogUuid
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) GetDatabase() *string {
	return s.Database
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) GetDatabaseUuid() *string {
	return s.DatabaseUuid
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) GetFilterApplied() *bool {
	return s.FilterApplied
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) GetInjectedPredicate() *string {
	return s.InjectedPredicate
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) GetMatchType() *string {
	return s.MatchType
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) GetPermissionStatus() *string {
	return s.PermissionStatus
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) GetRowRuleId() *string {
	return s.RowRuleId
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) GetRuleName() *string {
	return s.RuleName
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) GetTableName() *string {
	return s.TableName
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) GetUnAuthorizedPredicate() *string {
	return s.UnAuthorizedPredicate
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) SetCatalogUuid(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows {
	s.CatalogUuid = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) SetDatabase(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows {
	s.Database = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) SetDatabaseUuid(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows {
	s.DatabaseUuid = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) SetFilterApplied(v bool) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows {
	s.FilterApplied = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) SetInjectedPredicate(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows {
	s.InjectedPredicate = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) SetMatchType(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows {
	s.MatchType = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) SetPermissionStatus(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows {
	s.PermissionStatus = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) SetRowRuleId(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows {
	s.RowRuleId = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) SetRuleName(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows {
	s.RuleName = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) SetTableName(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows {
	s.TableName = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) SetUnAuthorizedPredicate(v string) *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows {
	s.UnAuthorizedPredicate = &v
	return s
}

func (s *ListAgenticGlobalSqlExecutionHistoriesResponseBodyDataProtectedObjectsRows) Validate() error {
	return dara.Validate(s)
}
