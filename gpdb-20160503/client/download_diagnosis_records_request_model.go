// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDownloadDiagnosisRecordsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *DownloadDiagnosisRecordsRequest
	GetDBInstanceId() *string
	SetDatabase(v string) *DownloadDiagnosisRecordsRequest
	GetDatabase() *string
	SetEndTime(v string) *DownloadDiagnosisRecordsRequest
	GetEndTime() *string
	SetLang(v string) *DownloadDiagnosisRecordsRequest
	GetLang() *string
	SetQueryCondition(v string) *DownloadDiagnosisRecordsRequest
	GetQueryCondition() *string
	SetResourceGroupId(v string) *DownloadDiagnosisRecordsRequest
	GetResourceGroupId() *string
	SetStartTime(v string) *DownloadDiagnosisRecordsRequest
	GetStartTime() *string
	SetUser(v string) *DownloadDiagnosisRecordsRequest
	GetUser() *string
}

type DownloadDiagnosisRecordsRequest struct {
	// The instance ID.
	//
	// > You can call the [DescribeDBInstances](https://help.aliyun.com/document_detail/86911.html) operation to view the details of all AnalyticDB for PostgreSQL instances in a specific region, including the instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// gp-bp12ga6v69h86****
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The database name.
	//
	// This parameter is required.
	//
	// example:
	//
	// adbtest
	Database *string `json:"Database,omitempty" xml:"Database,omitempty"`
	// The end time of the query. The end time must be later than the start time. Specify the time in the <i>yyyy-MM-dd</i>T<i>HH:mm</i>Z format. The time must be in UTC.
	//
	// example:
	//
	// 2022-05-07T07:59Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The language of the downloaded file. Valid values:
	//
	// - **zh**: Simplified Chinese.
	//
	// - **en**: English.
	//
	// - **ja**: Japanese.
	//
	// - **zh-tw**: Traditional Chinese.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The query filter conditions in JSON format. Valid values:
	//
	// - `{"Type":"maxCost", "Value":"100"}`: The 100 queries with the longest execution duration.
	//
	// - `{"Type":"status","Value":"finished"}`: Completed queries.
	//
	// - `{"Type":"status","Value":"running"}`: Running queries.
	//
	// - `{"Type":"cost","Max":"200"}`: Short-duration queries, which are queries with an execution duration of less than 200 milliseconds.
	//
	// - `{"Type":"cost","Min":"200","Max":"60000"}`: Medium-duration queries, which are queries with an execution duration of 200 milliseconds or more but less than 1 minute.
	//
	// - `{"Type":"cost","Min":"60000"}`: Long-duration queries, which are queries with an execution duration of 1 minute or more.
	//
	// - `{"Type":"cost","Min":"30","Max":"50"}`: Custom-duration queries. You can specify the minimum and maximum execution duration of the queries. **Min*	- specifies the minimum execution duration, and **Max*	- specifies the maximum execution duration. Unit: milliseconds.
	//
	// example:
	//
	// { "Type":"maxCost", "Value":"100" }
	QueryCondition *string `json:"QueryCondition,omitempty" xml:"QueryCondition,omitempty"`
	// **[Deprecated]*	- This parameter is deprecated. You do not need to specify this parameter.
	//
	// example:
	//
	// null
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The start time of the query. Specify the time in the <i>yyyy-MM-dd</i>T<i>HH:mm</i>Z format. The time must be in UTC.
	//
	// example:
	//
	// 2022-05-07T06:59Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The username.
	//
	// example:
	//
	// adbpguser
	User *string `json:"User,omitempty" xml:"User,omitempty"`
}

func (s DownloadDiagnosisRecordsRequest) String() string {
	return dara.Prettify(s)
}

func (s DownloadDiagnosisRecordsRequest) GoString() string {
	return s.String()
}

func (s *DownloadDiagnosisRecordsRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *DownloadDiagnosisRecordsRequest) GetDatabase() *string {
	return s.Database
}

func (s *DownloadDiagnosisRecordsRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *DownloadDiagnosisRecordsRequest) GetLang() *string {
	return s.Lang
}

func (s *DownloadDiagnosisRecordsRequest) GetQueryCondition() *string {
	return s.QueryCondition
}

func (s *DownloadDiagnosisRecordsRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DownloadDiagnosisRecordsRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *DownloadDiagnosisRecordsRequest) GetUser() *string {
	return s.User
}

func (s *DownloadDiagnosisRecordsRequest) SetDBInstanceId(v string) *DownloadDiagnosisRecordsRequest {
	s.DBInstanceId = &v
	return s
}

func (s *DownloadDiagnosisRecordsRequest) SetDatabase(v string) *DownloadDiagnosisRecordsRequest {
	s.Database = &v
	return s
}

func (s *DownloadDiagnosisRecordsRequest) SetEndTime(v string) *DownloadDiagnosisRecordsRequest {
	s.EndTime = &v
	return s
}

func (s *DownloadDiagnosisRecordsRequest) SetLang(v string) *DownloadDiagnosisRecordsRequest {
	s.Lang = &v
	return s
}

func (s *DownloadDiagnosisRecordsRequest) SetQueryCondition(v string) *DownloadDiagnosisRecordsRequest {
	s.QueryCondition = &v
	return s
}

func (s *DownloadDiagnosisRecordsRequest) SetResourceGroupId(v string) *DownloadDiagnosisRecordsRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DownloadDiagnosisRecordsRequest) SetStartTime(v string) *DownloadDiagnosisRecordsRequest {
	s.StartTime = &v
	return s
}

func (s *DownloadDiagnosisRecordsRequest) SetUser(v string) *DownloadDiagnosisRecordsRequest {
	s.User = &v
	return s
}

func (s *DownloadDiagnosisRecordsRequest) Validate() error {
	return dara.Validate(s)
}
