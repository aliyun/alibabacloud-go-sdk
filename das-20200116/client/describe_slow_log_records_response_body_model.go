// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSlowLogRecordsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeSlowLogRecordsResponseBody
	GetCode() *string
	SetData(v *DescribeSlowLogRecordsResponseBodyData) *DescribeSlowLogRecordsResponseBody
	GetData() *DescribeSlowLogRecordsResponseBodyData
	SetMessage(v string) *DescribeSlowLogRecordsResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeSlowLogRecordsResponseBody
	GetRequestId() *string
	SetSuccess(v string) *DescribeSlowLogRecordsResponseBody
	GetSuccess() *string
}

type DescribeSlowLogRecordsResponseBody struct {
	// The status code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// DBLogRecords<SlowLogItem>
	Data *DescribeSlowLogRecordsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The message returned for the request.
	//
	// > If the request is successful, **Successful*	- is returned. If the request fails, an error message such as an error code is returned.
	//
	// example:
	//
	// Successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A1C79EE2-D04D-571B-8C60-961FAF8E****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful. Valid values:
	//
	// - **true**: The request was successful.
	//
	// - **false**: The request failed.
	//
	// example:
	//
	// true
	Success *string `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeSlowLogRecordsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSlowLogRecordsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSlowLogRecordsResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeSlowLogRecordsResponseBody) GetData() *DescribeSlowLogRecordsResponseBodyData {
	return s.Data
}

func (s *DescribeSlowLogRecordsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeSlowLogRecordsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeSlowLogRecordsResponseBody) GetSuccess() *string {
	return s.Success
}

func (s *DescribeSlowLogRecordsResponseBody) SetCode(v string) *DescribeSlowLogRecordsResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBody) SetData(v *DescribeSlowLogRecordsResponseBodyData) *DescribeSlowLogRecordsResponseBody {
	s.Data = v
	return s
}

func (s *DescribeSlowLogRecordsResponseBody) SetMessage(v string) *DescribeSlowLogRecordsResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBody) SetRequestId(v string) *DescribeSlowLogRecordsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBody) SetSuccess(v string) *DescribeSlowLogRecordsResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSlowLogRecordsResponseBodyData struct {
	// The numeric ID of the instance.
	//
	// example:
	//
	// 100
	DbInstanceId *int64 `json:"DbInstanceId,omitempty" xml:"DbInstanceId,omitempty"`
	// The instance ID.
	//
	// example:
	//
	// rm-bp157g54vy772****
	DbInstanceName *string `json:"DbInstanceName,omitempty" xml:"DbInstanceName,omitempty"`
	// The end time of the query results. The time is in the YYYY-MM-DDTHH:mm:ssZ format.
	//
	// example:
	//
	// 1672617600000
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The number of items in the log list on the current page.
	//
	// example:
	//
	// 10
	ItemsNumbers *int64 `json:"ItemsNumbers,omitempty" xml:"ItemsNumbers,omitempty"`
	// The returned data.
	Logs []*DescribeSlowLogRecordsResponseBodyDataLogs `json:"Logs,omitempty" xml:"Logs,omitempty" type:"Repeated"`
	// The maximum number of records per page for paging. Valid values: 5 to 100.
	//
	// example:
	//
	// 20
	MaxRecordsPerPage *int32 `json:"MaxRecordsPerPage,omitempty" xml:"MaxRecordsPerPage,omitempty"`
	// The node ID.
	//
	// example:
	//
	// node123
	NodeId *string `json:"NodeId,omitempty" xml:"NodeId,omitempty"`
	// The page number for paging. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumbers *int32 `json:"PageNumbers,omitempty" xml:"PageNumbers,omitempty"`
	// The start time of the query results. The time is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1672531200000
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The total number of records.
	//
	// example:
	//
	// 100
	TotalRecords *int64 `json:"TotalRecords,omitempty" xml:"TotalRecords,omitempty"`
}

func (s DescribeSlowLogRecordsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DescribeSlowLogRecordsResponseBodyData) GoString() string {
	return s.String()
}

func (s *DescribeSlowLogRecordsResponseBodyData) GetDbInstanceId() *int64 {
	return s.DbInstanceId
}

func (s *DescribeSlowLogRecordsResponseBodyData) GetDbInstanceName() *string {
	return s.DbInstanceName
}

func (s *DescribeSlowLogRecordsResponseBodyData) GetEndTime() *string {
	return s.EndTime
}

func (s *DescribeSlowLogRecordsResponseBodyData) GetItemsNumbers() *int64 {
	return s.ItemsNumbers
}

func (s *DescribeSlowLogRecordsResponseBodyData) GetLogs() []*DescribeSlowLogRecordsResponseBodyDataLogs {
	return s.Logs
}

func (s *DescribeSlowLogRecordsResponseBodyData) GetMaxRecordsPerPage() *int32 {
	return s.MaxRecordsPerPage
}

func (s *DescribeSlowLogRecordsResponseBodyData) GetNodeId() *string {
	return s.NodeId
}

func (s *DescribeSlowLogRecordsResponseBodyData) GetPageNumbers() *int32 {
	return s.PageNumbers
}

func (s *DescribeSlowLogRecordsResponseBodyData) GetStartTime() *string {
	return s.StartTime
}

func (s *DescribeSlowLogRecordsResponseBodyData) GetTotalRecords() *int64 {
	return s.TotalRecords
}

func (s *DescribeSlowLogRecordsResponseBodyData) SetDbInstanceId(v int64) *DescribeSlowLogRecordsResponseBodyData {
	s.DbInstanceId = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyData) SetDbInstanceName(v string) *DescribeSlowLogRecordsResponseBodyData {
	s.DbInstanceName = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyData) SetEndTime(v string) *DescribeSlowLogRecordsResponseBodyData {
	s.EndTime = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyData) SetItemsNumbers(v int64) *DescribeSlowLogRecordsResponseBodyData {
	s.ItemsNumbers = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyData) SetLogs(v []*DescribeSlowLogRecordsResponseBodyDataLogs) *DescribeSlowLogRecordsResponseBodyData {
	s.Logs = v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyData) SetMaxRecordsPerPage(v int32) *DescribeSlowLogRecordsResponseBodyData {
	s.MaxRecordsPerPage = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyData) SetNodeId(v string) *DescribeSlowLogRecordsResponseBodyData {
	s.NodeId = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyData) SetPageNumbers(v int32) *DescribeSlowLogRecordsResponseBodyData {
	s.PageNumbers = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyData) SetStartTime(v string) *DescribeSlowLogRecordsResponseBodyData {
	s.StartTime = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyData) SetTotalRecords(v int64) *DescribeSlowLogRecordsResponseBodyData {
	s.TotalRecords = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyData) Validate() error {
	if s.Logs != nil {
		for _, item := range s.Logs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSlowLogRecordsResponseBodyDataLogs struct {
	// The username.
	//
	// example:
	//
	// user1
	AccountName *string `json:"AccountName,omitempty" xml:"AccountName,omitempty"`
	// The name of the application.
	//
	// > This parameter is supported only by ApsaraDB RDS for SQL Server instances.
	//
	// example:
	//
	// MyApp
	ApplicationName *string `json:"ApplicationName,omitempty" xml:"ApplicationName,omitempty"`
	// The CPU query time.
	//
	// > This parameter is supported only by ApsaraDB RDS for SQL Server instances.
	//
	// example:
	//
	// 50
	CPUTime *float64 `json:"CPUTime,omitempty" xml:"CPUTime,omitempty"`
	// The CPU query time in seconds.
	//
	// > This parameter is supported only by ApsaraDB RDS for SQL Server instances.
	//
	// example:
	//
	// 100
	CPUTimeSeconds *float64 `json:"CPUTimeSeconds,omitempty" xml:"CPUTimeSeconds,omitempty"`
	// The IP address of the client that connects to the Redis proxy.
	//
	// example:
	//
	// 172.16.15.204
	ClientIp *string `json:"ClientIp,omitempty" xml:"ClientIp,omitempty"`
	// The command executed at the Redis proxy layer.
	//
	// example:
	//
	// GET
	Cmd *string `json:"Cmd,omitempty" xml:"Cmd,omitempty"`
	// The slow query statement.
	//
	// > This parameter is supported only by Tair (Redis OSS-compatible) instances.
	//
	// example:
	//
	// GET async_c4d163675f44fe83f6214cf9ba5exxxx
	Command *string `json:"Command,omitempty" xml:"Command,omitempty"`
	// The name of the database.
	//
	// example:
	//
	// test
	DBName *string `json:"DBName,omitempty" xml:"DBName,omitempty"`
	// Redis Proxy DbId
	//
	// example:
	//
	// r-uf6cfc5e1bcb1xxx-db-5
	DbId *string `json:"DbId,omitempty" xml:"DbId,omitempty"`
	// The instance ID.
	//
	// example:
	//
	// rm-2zebg30mk056g****
	DbInstanceName *string `json:"DbInstanceName,omitempty" xml:"DbInstanceName,omitempty"`
	// The number of documents scanned when the MongoDB operation is executed.
	//
	// example:
	//
	// 100
	DocsExamined *string `json:"DocsExamined,omitempty" xml:"DocsExamined,omitempty"`
	// The extended field, which contains additional information about the SQL execution.
	//
	// > This parameter is supported only by PolarDB for MySQL instances.
	//
	// example:
	//
	// {"use_imci": 0, "imci_flag": 2, "pq_workers": 0, "estimated_cost": 0, "estimated_cost_imci": -1}
	ExtText *string `json:"ExtText,omitempty" xml:"ExtText,omitempty"`
	// Indicates whether the SQL statement was executed successfully. A value of 0 indicates success, and a non-zero value indicates a failed execution.
	//
	// > This parameter is supported only by ApsaraDB for Lindorm instances.
	//
	// example:
	//
	// 1
	Fail *string `json:"Fail,omitempty" xml:"Fail,omitempty"`
	// The number of pulled rows on the compute node (CN) of a PolarDB-X 2.0 instance.
	//
	// > This parameter is supported only by PolarDB-X 2.0 instances.
	//
	// example:
	//
	// 10
	Frows *int64 `json:"Frows,omitempty" xml:"Frows,omitempty"`
	// The source.
	//
	// example:
	//
	// 192.168.1.1
	HostAddress *string `json:"HostAddress,omitempty" xml:"HostAddress,omitempty"`
	// The number of I/O writes.
	//
	// > This parameter is supported only by ApsaraDB RDS for SQL Server instances.
	//
	// example:
	//
	// 1
	IOWrites *int64 `json:"IOWrites,omitempty" xml:"IOWrites,omitempty"`
	// The name of the instance.
	//
	// example:
	//
	// test
	InsName *string `json:"InsName,omitempty" xml:"InsName,omitempty"`
	// The number of index entries scanned in MongoDB.
	//
	// example:
	//
	// valueA
	KeysExamined *string `json:"KeysExamined,omitempty" xml:"KeysExamined,omitempty"`
	// The number of rows affected by the last statement.
	//
	// > This parameter is supported only by ApsaraDB RDS for SQL Server instances.
	//
	// example:
	//
	// 10
	LastRowsCountAffected *int64 `json:"LastRowsCountAffected,omitempty" xml:"LastRowsCountAffected,omitempty"`
	// The lock wait time.
	//
	// example:
	//
	// 100
	LockTime *float64 `json:"LockTime,omitempty" xml:"LockTime,omitempty"`
	// The lock wait time in seconds.
	//
	// example:
	//
	// 100
	LockTimeSeconds *float64 `json:"LockTimeSeconds,omitempty" xml:"LockTimeSeconds,omitempty"`
	// The number of logical reads.
	//
	// > This parameter is supported only by ApsaraDB RDS for SQL Server instances.
	//
	// example:
	//
	// 1
	LogicalIOReads *int64 `json:"LogicalIOReads,omitempty" xml:"LogicalIOReads,omitempty"`
	// The namespace.
	//
	// > This parameter is supported only by ApsaraDB for MongoDB instances.
	//
	// example:
	//
	// app.event
	Namespace *string `json:"Namespace,omitempty" xml:"Namespace,omitempty"`
	// The node ID.
	//
	// example:
	//
	// r-uf6cfc5e1xxx-proxy-11
	NodeId *string `json:"NodeId,omitempty" xml:"NodeId,omitempty"`
	// The operation type.
	//
	// > This parameter is supported only by ApsaraDB for MongoDB instances.
	//
	// example:
	//
	// getMore
	OpType *string `json:"OpType,omitempty" xml:"OpType,omitempty"`
	// The execution time at the Redis proxy layer.
	//
	// example:
	//
	// 2026-09-18 10:54:55.311
	OriginTime *string `json:"OriginTime,omitempty" xml:"OriginTime,omitempty"`
	// The parameter values passed to the SQL statement in parameterized query scenarios. Multiple parameters are separated by commas.
	//
	// > This parameter is supported only by ApsaraDB for Lindorm instances.
	//
	// example:
	//
	// [ 0x61, 2 , 1000 , 2000 ]
	Params *string `json:"Params,omitempty" xml:"Params,omitempty"`
	// The number of physical reads.
	//
	// > This parameter is supported only by ApsaraDB RDS for SQL Server instances.
	//
	// example:
	//
	// 1
	PhysicalIOReads *int64 `json:"PhysicalIOReads,omitempty" xml:"PhysicalIOReads,omitempty"`
	// The SQL template.
	//
	// example:
	//
	// SELECT 	- FROM my_table WHERE ROWNUM <= 10
	Psql *string `json:"Psql,omitempty" xml:"Psql,omitempty"`
	// The query ID.
	//
	// > This parameter is supported only by ApsaraDB for MongoDB instances.
	//
	// example:
	//
	// d236d0c4ae8485f6ffe5fdbe5e1bdxxx
	QueryId *string `json:"QueryId,omitempty" xml:"QueryId,omitempty"`
	// The start time of the query. The time is in the yyyy-MM-dd hh:mm:ss format (UTC).
	//
	// example:
	//
	// 2024-04-01 11:00:00
	QueryStartTime *string `json:"QueryStartTime,omitempty" xml:"QueryStartTime,omitempty"`
	// The query duration.
	//
	// example:
	//
	// 121
	QueryTime *int64 `json:"QueryTime,omitempty" xml:"QueryTime,omitempty"`
	// The query duration in seconds.
	//
	// example:
	//
	// 100
	QueryTimeSeconds *float64 `json:"QueryTimeSeconds,omitempty" xml:"QueryTimeSeconds,omitempty"`
	// The information returned when a slow query execution error occurs.
	//
	// > This parameter is supported only by ApsaraDB for Lindorm instances.
	//
	// example:
	//
	// Query execution was interrupted
	Reason *string `json:"Reason,omitempty" xml:"Reason,omitempty"`
	// The unique identifier of the slow query log record.
	//
	// > This parameter is supported only by ApsaraDB for Lindorm instances.
	//
	// example:
	//
	// d0d033a2-5111-4b8f-bb77-8ba11f0124bd
	ReqId *string `json:"ReqId,omitempty" xml:"ReqId,omitempty"`
	// The size of the request packet at the Redis proxy layer in bytes.
	//
	// example:
	//
	// 58
	RequestSize *int64 `json:"RequestSize,omitempty" xml:"RequestSize,omitempty"`
	// The size of the response packet at the Redis proxy layer in bytes.
	//
	// example:
	//
	// 1535916
	ResponseSize *int64 `json:"ResponseSize,omitempty" xml:"ResponseSize,omitempty"`
	// The number of returned items.
	//
	// example:
	//
	// test
	ReturnItemNumbers *string `json:"ReturnItemNumbers,omitempty" xml:"ReturnItemNumbers,omitempty"`
	// The number of returned rows.
	//
	// > This parameter is supported only by ApsaraDB for MongoDB instances.
	//
	// example:
	//
	// 20
	ReturnNum *string `json:"ReturnNum,omitempty" xml:"ReturnNum,omitempty"`
	// The total number of updated or returned rows on the compute node of a PolarDB-X 2.0 database instance.
	//
	// > This parameter is supported only by PolarDB-X 2.0 instances.
	//
	// example:
	//
	// 20
	Rows *int64 `json:"Rows,omitempty" xml:"Rows,omitempty"`
	// The number of affected rows.
	//
	// > This parameter is supported only by ApsaraDB RDS for SQL Server instances.
	//
	// example:
	//
	// 10
	RowsCountAffected *int64 `json:"RowsCountAffected,omitempty" xml:"RowsCountAffected,omitempty"`
	// The number of scanned rows.
	//
	// example:
	//
	// 100
	RowsExamined *int64 `json:"RowsExamined,omitempty" xml:"RowsExamined,omitempty"`
	// The number of returned rows.
	//
	// example:
	//
	// 10
	RowsSent *int64 `json:"RowsSent,omitempty" xml:"RowsSent,omitempty"`
	// The total response time at the Redis proxy layer in microseconds.
	//
	// example:
	//
	// 2055
	Rt *int64 `json:"Rt,omitempty" xml:"Rt,omitempty"`
	// The SQL text.
	//
	// example:
	//
	// SELECT 	- FROM my_table WHERE ROWNUM <= 10
	SQLText *string `json:"SQLText,omitempty" xml:"SQLText,omitempty"`
	// The data schema.
	//
	// example:
	//
	// HTTPS
	Scheme *string `json:"Scheme,omitempty" xml:"Scheme,omitempty"`
	// The number of requests to the data node (DN) from the compute node (CN) of a PolarDB-X 2.0 instance.
	//
	// > This parameter is supported only by PolarDB-X 2.0 instances.
	//
	// example:
	//
	// 10
	Scnt *int64 `json:"Scnt,omitempty" xml:"Scnt,omitempty"`
	// The SQL template ID.
	//
	// example:
	//
	// sqlId
	SqlId *string `json:"SqlId,omitempty" xml:"SqlId,omitempty"`
	// The tag.
	SqlTag *DescribeSlowLogRecordsResponseBodyDataLogsSqlTag `json:"SqlTag,omitempty" xml:"SqlTag,omitempty" type:"Struct"`
	// The type of the SQL statement. Valid values:
	//
	// - **SELECT**
	//
	// - **UPDATE**
	//
	// - **DELETE**
	//
	// example:
	//
	// SELECT
	SqlType *string `json:"SqlType,omitempty" xml:"SqlType,omitempty"`
	// The child instance ID.
	//
	// example:
	//
	// r-8vb219d10038****
	SubInstanceId *string `json:"SubInstanceId,omitempty" xml:"SubInstanceId,omitempty"`
	// The name of the table.
	//
	// example:
	//
	// tableNameExample
	TableName *string `json:"TableName,omitempty" xml:"TableName,omitempty"`
	// The template ID of a PolarDB-X 2.0 instance.
	//
	// > This parameter is supported only by PolarDB-X 2.0 instances.
	//
	// example:
	//
	// 6a63b6ac4572abfaef7d1163f684****
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The thread ID.
	//
	// example:
	//
	// 57472578
	ThreadId *string `json:"ThreadId,omitempty" xml:"ThreadId,omitempty"`
	// The log time. The time is a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1747118812
	Timestamp *int64 `json:"Timestamp,omitempty" xml:"Timestamp,omitempty"`
	// The trace ID of a PolarDB-X 2.0 instance, which is the execution ID of the SQL statement on the data node.
	//
	// > This parameter is supported only by PolarDB-X 2.0 instances.
	//
	// example:
	//
	// 074ce334-5247-40b9-b0c1-158aea5d****
	TraceId *string `json:"TraceId,omitempty" xml:"TraceId,omitempty"`
}

func (s DescribeSlowLogRecordsResponseBodyDataLogs) String() string {
	return dara.Prettify(s)
}

func (s DescribeSlowLogRecordsResponseBodyDataLogs) GoString() string {
	return s.String()
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetAccountName() *string {
	return s.AccountName
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetApplicationName() *string {
	return s.ApplicationName
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetCPUTime() *float64 {
	return s.CPUTime
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetCPUTimeSeconds() *float64 {
	return s.CPUTimeSeconds
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetClientIp() *string {
	return s.ClientIp
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetCmd() *string {
	return s.Cmd
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetCommand() *string {
	return s.Command
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetDBName() *string {
	return s.DBName
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetDbId() *string {
	return s.DbId
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetDbInstanceName() *string {
	return s.DbInstanceName
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetDocsExamined() *string {
	return s.DocsExamined
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetExtText() *string {
	return s.ExtText
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetFail() *string {
	return s.Fail
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetFrows() *int64 {
	return s.Frows
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetHostAddress() *string {
	return s.HostAddress
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetIOWrites() *int64 {
	return s.IOWrites
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetInsName() *string {
	return s.InsName
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetKeysExamined() *string {
	return s.KeysExamined
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetLastRowsCountAffected() *int64 {
	return s.LastRowsCountAffected
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetLockTime() *float64 {
	return s.LockTime
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetLockTimeSeconds() *float64 {
	return s.LockTimeSeconds
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetLogicalIOReads() *int64 {
	return s.LogicalIOReads
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetNamespace() *string {
	return s.Namespace
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetNodeId() *string {
	return s.NodeId
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetOpType() *string {
	return s.OpType
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetOriginTime() *string {
	return s.OriginTime
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetParams() *string {
	return s.Params
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetPhysicalIOReads() *int64 {
	return s.PhysicalIOReads
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetPsql() *string {
	return s.Psql
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetQueryId() *string {
	return s.QueryId
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetQueryStartTime() *string {
	return s.QueryStartTime
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetQueryTime() *int64 {
	return s.QueryTime
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetQueryTimeSeconds() *float64 {
	return s.QueryTimeSeconds
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetReason() *string {
	return s.Reason
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetReqId() *string {
	return s.ReqId
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetRequestSize() *int64 {
	return s.RequestSize
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetResponseSize() *int64 {
	return s.ResponseSize
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetReturnItemNumbers() *string {
	return s.ReturnItemNumbers
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetReturnNum() *string {
	return s.ReturnNum
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetRows() *int64 {
	return s.Rows
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetRowsCountAffected() *int64 {
	return s.RowsCountAffected
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetRowsExamined() *int64 {
	return s.RowsExamined
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetRowsSent() *int64 {
	return s.RowsSent
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetRt() *int64 {
	return s.Rt
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetSQLText() *string {
	return s.SQLText
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetScheme() *string {
	return s.Scheme
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetScnt() *int64 {
	return s.Scnt
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetSqlId() *string {
	return s.SqlId
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetSqlTag() *DescribeSlowLogRecordsResponseBodyDataLogsSqlTag {
	return s.SqlTag
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetSqlType() *string {
	return s.SqlType
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetSubInstanceId() *string {
	return s.SubInstanceId
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetTableName() *string {
	return s.TableName
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetTemplateId() *string {
	return s.TemplateId
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetThreadId() *string {
	return s.ThreadId
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetTimestamp() *int64 {
	return s.Timestamp
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) GetTraceId() *string {
	return s.TraceId
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetAccountName(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.AccountName = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetApplicationName(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.ApplicationName = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetCPUTime(v float64) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.CPUTime = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetCPUTimeSeconds(v float64) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.CPUTimeSeconds = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetClientIp(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.ClientIp = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetCmd(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.Cmd = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetCommand(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.Command = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetDBName(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.DBName = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetDbId(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.DbId = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetDbInstanceName(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.DbInstanceName = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetDocsExamined(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.DocsExamined = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetExtText(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.ExtText = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetFail(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.Fail = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetFrows(v int64) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.Frows = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetHostAddress(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.HostAddress = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetIOWrites(v int64) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.IOWrites = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetInsName(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.InsName = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetKeysExamined(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.KeysExamined = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetLastRowsCountAffected(v int64) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.LastRowsCountAffected = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetLockTime(v float64) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.LockTime = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetLockTimeSeconds(v float64) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.LockTimeSeconds = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetLogicalIOReads(v int64) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.LogicalIOReads = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetNamespace(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.Namespace = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetNodeId(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.NodeId = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetOpType(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.OpType = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetOriginTime(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.OriginTime = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetParams(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.Params = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetPhysicalIOReads(v int64) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.PhysicalIOReads = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetPsql(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.Psql = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetQueryId(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.QueryId = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetQueryStartTime(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.QueryStartTime = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetQueryTime(v int64) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.QueryTime = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetQueryTimeSeconds(v float64) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.QueryTimeSeconds = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetReason(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.Reason = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetReqId(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.ReqId = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetRequestSize(v int64) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.RequestSize = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetResponseSize(v int64) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.ResponseSize = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetReturnItemNumbers(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.ReturnItemNumbers = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetReturnNum(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.ReturnNum = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetRows(v int64) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.Rows = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetRowsCountAffected(v int64) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.RowsCountAffected = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetRowsExamined(v int64) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.RowsExamined = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetRowsSent(v int64) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.RowsSent = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetRt(v int64) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.Rt = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetSQLText(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.SQLText = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetScheme(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.Scheme = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetScnt(v int64) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.Scnt = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetSqlId(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.SqlId = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetSqlTag(v *DescribeSlowLogRecordsResponseBodyDataLogsSqlTag) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.SqlTag = v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetSqlType(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.SqlType = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetSubInstanceId(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.SubInstanceId = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetTableName(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.TableName = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetTemplateId(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.TemplateId = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetThreadId(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.ThreadId = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetTimestamp(v int64) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.Timestamp = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) SetTraceId(v string) *DescribeSlowLogRecordsResponseBodyDataLogs {
	s.TraceId = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogs) Validate() error {
	if s.SqlTag != nil {
		if err := s.SqlTag.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSlowLogRecordsResponseBodyDataLogsSqlTag struct {
	// The comment.
	//
	// example:
	//
	// test
	Comments *string `json:"Comments,omitempty" xml:"Comments,omitempty"`
	// The SQL ID.
	//
	// example:
	//
	// 8ad7069f236bcdaaa9b3ae4b6299****
	SqlId *string `json:"SqlId,omitempty" xml:"SqlId,omitempty"`
	// Multiple tags separated by commas.
	//
	// example:
	//
	// DAS_IMPORTANT,DAS_IN_PLAN
	Tags *string `json:"Tags,omitempty" xml:"Tags,omitempty"`
}

func (s DescribeSlowLogRecordsResponseBodyDataLogsSqlTag) String() string {
	return dara.Prettify(s)
}

func (s DescribeSlowLogRecordsResponseBodyDataLogsSqlTag) GoString() string {
	return s.String()
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogsSqlTag) GetComments() *string {
	return s.Comments
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogsSqlTag) GetSqlId() *string {
	return s.SqlId
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogsSqlTag) GetTags() *string {
	return s.Tags
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogsSqlTag) SetComments(v string) *DescribeSlowLogRecordsResponseBodyDataLogsSqlTag {
	s.Comments = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogsSqlTag) SetSqlId(v string) *DescribeSlowLogRecordsResponseBodyDataLogsSqlTag {
	s.SqlId = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogsSqlTag) SetTags(v string) *DescribeSlowLogRecordsResponseBodyDataLogsSqlTag {
	s.Tags = &v
	return s
}

func (s *DescribeSlowLogRecordsResponseBodyDataLogsSqlTag) Validate() error {
	return dara.Validate(s)
}
