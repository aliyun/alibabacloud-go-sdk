// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAuditLogRecordsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *DescribeAuditLogRecordsResponseBody
	GetDBClusterId() *string
	SetItems(v []*DescribeAuditLogRecordsResponseBodyItems) *DescribeAuditLogRecordsResponseBody
	GetItems() []*DescribeAuditLogRecordsResponseBodyItems
	SetPageNumber(v string) *DescribeAuditLogRecordsResponseBody
	GetPageNumber() *string
	SetPageSize(v string) *DescribeAuditLogRecordsResponseBody
	GetPageSize() *string
	SetRequestId(v string) *DescribeAuditLogRecordsResponseBody
	GetRequestId() *string
	SetTotalCount(v string) *DescribeAuditLogRecordsResponseBody
	GetTotalCount() *string
}

type DescribeAuditLogRecordsResponseBody struct {
	// <props="china">The ID of the cluster. The cluster is of Enterprise Edition, Basic Edition, or Data Lakehouse Edition.
	//
	// <props="intl">The ID of the Data Lakehouse Edition cluster.
	//
	// example:
	//
	// amv-t4nj8619bz2w3****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The list.
	Items []*DescribeAuditLogRecordsResponseBodyItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *string `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *string `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 8A564B7F-8C00-43C0-8EC5-919FBB70573
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 6974
	TotalCount *string `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeAuditLogRecordsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeAuditLogRecordsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeAuditLogRecordsResponseBody) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *DescribeAuditLogRecordsResponseBody) GetItems() []*DescribeAuditLogRecordsResponseBodyItems {
	return s.Items
}

func (s *DescribeAuditLogRecordsResponseBody) GetPageNumber() *string {
	return s.PageNumber
}

func (s *DescribeAuditLogRecordsResponseBody) GetPageSize() *string {
	return s.PageSize
}

func (s *DescribeAuditLogRecordsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeAuditLogRecordsResponseBody) GetTotalCount() *string {
	return s.TotalCount
}

func (s *DescribeAuditLogRecordsResponseBody) SetDBClusterId(v string) *DescribeAuditLogRecordsResponseBody {
	s.DBClusterId = &v
	return s
}

func (s *DescribeAuditLogRecordsResponseBody) SetItems(v []*DescribeAuditLogRecordsResponseBodyItems) *DescribeAuditLogRecordsResponseBody {
	s.Items = v
	return s
}

func (s *DescribeAuditLogRecordsResponseBody) SetPageNumber(v string) *DescribeAuditLogRecordsResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeAuditLogRecordsResponseBody) SetPageSize(v string) *DescribeAuditLogRecordsResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeAuditLogRecordsResponseBody) SetRequestId(v string) *DescribeAuditLogRecordsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeAuditLogRecordsResponseBody) SetTotalCount(v string) *DescribeAuditLogRecordsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeAuditLogRecordsResponseBody) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeAuditLogRecordsResponseBodyItems struct {
	// The communication ID.
	//
	// example:
	//
	// 14356****
	ConnId *string `json:"ConnId,omitempty" xml:"ConnId,omitempty"`
	// The name of the database in which the target SQL statement is executed.
	//
	// example:
	//
	// adb_demo
	DBName *string `json:"DBName,omitempty" xml:"DBName,omitempty"`
	// - For Serverless SQL execution, this field is returned and indicates the error code if an exception occurs.
	//
	// - For data warehouse instance SQL execution, this field is not returned if an exception occurs.
	//
	// example:
	//
	// XX_ERROR
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// - For Serverless SQL execution, this field is returned and indicates the error message if an exception occurs.
	//
	// - For data warehouse instance SQL execution, this field is not returned if an exception occurs.
	//
	// example:
	//
	// line 1:8: Column \"xxx\" cannot be resolved. Did you mean \"xxx\" or \"xxxx\"?
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The start time when the target SQL statement is executed. The time is displayed in the local time zone and in the yyyy-MM-dd HH:mm:ss format.
	//
	// example:
	//
	// 2022-08-12 10:10:00
	ExecuteTime *string `json:"ExecuteTime,omitempty" xml:"ExecuteTime,omitempty"`
	// The start time when the target SQL statement is executed. The value is a timestamp in milliseconds.
	//
	// example:
	//
	// 1774600396584
	ExecuteTimestamp *int64 `json:"ExecuteTimestamp,omitempty" xml:"ExecuteTimestamp,omitempty"`
	// Indicates whether diagnostic information is included.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// true
	HasDiagnosticInfo *bool `json:"HasDiagnosticInfo,omitempty" xml:"HasDiagnosticInfo,omitempty"`
	// The IP address and port number of the client that executes the target SQL statement.
	//
	// example:
	//
	// 100.104.XX.XX:43908
	HostAddress *string `json:"HostAddress,omitempty" xml:"HostAddress,omitempty"`
	// The task ID.
	//
	// example:
	//
	// 202106081752021720161662490345362390
	ProcessID *string `json:"ProcessID,omitempty" xml:"ProcessID,omitempty"`
	// The details of the SQL statement.
	//
	// example:
	//
	// SELECT 	- FROM adb_hdfs_import_source
	SQLText *string `json:"SQLText,omitempty" xml:"SQLText,omitempty"`
	// The type of the target SQL statement.
	//
	// example:
	//
	// SELECT
	SQLType *string `json:"SQLType,omitempty" xml:"SQLType,omitempty"`
	// Indicates whether the target SQL statement is successfully executed. Valid values:
	//
	// - **true**: The execution is successful.
	//
	// - **false**: The execution fails.
	//
	// example:
	//
	// true
	Succeed *string `json:"Succeed,omitempty" xml:"Succeed,omitempty"`
	// The execution duration of the target SQL statement. Unit: milliseconds.
	//
	// example:
	//
	// 216
	TotalTime *string `json:"TotalTime,omitempty" xml:"TotalTime,omitempty"`
	// The username of the user who executes the target SQL statement.
	//
	// example:
	//
	// test
	User *string `json:"User,omitempty" xml:"User,omitempty"`
}

func (s DescribeAuditLogRecordsResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s DescribeAuditLogRecordsResponseBodyItems) GoString() string {
	return s.String()
}

func (s *DescribeAuditLogRecordsResponseBodyItems) GetConnId() *string {
	return s.ConnId
}

func (s *DescribeAuditLogRecordsResponseBodyItems) GetDBName() *string {
	return s.DBName
}

func (s *DescribeAuditLogRecordsResponseBodyItems) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *DescribeAuditLogRecordsResponseBodyItems) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *DescribeAuditLogRecordsResponseBodyItems) GetExecuteTime() *string {
	return s.ExecuteTime
}

func (s *DescribeAuditLogRecordsResponseBodyItems) GetExecuteTimestamp() *int64 {
	return s.ExecuteTimestamp
}

func (s *DescribeAuditLogRecordsResponseBodyItems) GetHasDiagnosticInfo() *bool {
	return s.HasDiagnosticInfo
}

func (s *DescribeAuditLogRecordsResponseBodyItems) GetHostAddress() *string {
	return s.HostAddress
}

func (s *DescribeAuditLogRecordsResponseBodyItems) GetProcessID() *string {
	return s.ProcessID
}

func (s *DescribeAuditLogRecordsResponseBodyItems) GetSQLText() *string {
	return s.SQLText
}

func (s *DescribeAuditLogRecordsResponseBodyItems) GetSQLType() *string {
	return s.SQLType
}

func (s *DescribeAuditLogRecordsResponseBodyItems) GetSucceed() *string {
	return s.Succeed
}

func (s *DescribeAuditLogRecordsResponseBodyItems) GetTotalTime() *string {
	return s.TotalTime
}

func (s *DescribeAuditLogRecordsResponseBodyItems) GetUser() *string {
	return s.User
}

func (s *DescribeAuditLogRecordsResponseBodyItems) SetConnId(v string) *DescribeAuditLogRecordsResponseBodyItems {
	s.ConnId = &v
	return s
}

func (s *DescribeAuditLogRecordsResponseBodyItems) SetDBName(v string) *DescribeAuditLogRecordsResponseBodyItems {
	s.DBName = &v
	return s
}

func (s *DescribeAuditLogRecordsResponseBodyItems) SetErrorCode(v string) *DescribeAuditLogRecordsResponseBodyItems {
	s.ErrorCode = &v
	return s
}

func (s *DescribeAuditLogRecordsResponseBodyItems) SetErrorMessage(v string) *DescribeAuditLogRecordsResponseBodyItems {
	s.ErrorMessage = &v
	return s
}

func (s *DescribeAuditLogRecordsResponseBodyItems) SetExecuteTime(v string) *DescribeAuditLogRecordsResponseBodyItems {
	s.ExecuteTime = &v
	return s
}

func (s *DescribeAuditLogRecordsResponseBodyItems) SetExecuteTimestamp(v int64) *DescribeAuditLogRecordsResponseBodyItems {
	s.ExecuteTimestamp = &v
	return s
}

func (s *DescribeAuditLogRecordsResponseBodyItems) SetHasDiagnosticInfo(v bool) *DescribeAuditLogRecordsResponseBodyItems {
	s.HasDiagnosticInfo = &v
	return s
}

func (s *DescribeAuditLogRecordsResponseBodyItems) SetHostAddress(v string) *DescribeAuditLogRecordsResponseBodyItems {
	s.HostAddress = &v
	return s
}

func (s *DescribeAuditLogRecordsResponseBodyItems) SetProcessID(v string) *DescribeAuditLogRecordsResponseBodyItems {
	s.ProcessID = &v
	return s
}

func (s *DescribeAuditLogRecordsResponseBodyItems) SetSQLText(v string) *DescribeAuditLogRecordsResponseBodyItems {
	s.SQLText = &v
	return s
}

func (s *DescribeAuditLogRecordsResponseBodyItems) SetSQLType(v string) *DescribeAuditLogRecordsResponseBodyItems {
	s.SQLType = &v
	return s
}

func (s *DescribeAuditLogRecordsResponseBodyItems) SetSucceed(v string) *DescribeAuditLogRecordsResponseBodyItems {
	s.Succeed = &v
	return s
}

func (s *DescribeAuditLogRecordsResponseBodyItems) SetTotalTime(v string) *DescribeAuditLogRecordsResponseBodyItems {
	s.TotalTime = &v
	return s
}

func (s *DescribeAuditLogRecordsResponseBodyItems) SetUser(v string) *DescribeAuditLogRecordsResponseBodyItems {
	s.User = &v
	return s
}

func (s *DescribeAuditLogRecordsResponseBodyItems) Validate() error {
	return dara.Validate(s)
}
