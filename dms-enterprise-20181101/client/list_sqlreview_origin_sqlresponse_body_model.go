// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSQLReviewOriginSQLResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetErrorCode(v string) *ListSQLReviewOriginSQLResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *ListSQLReviewOriginSQLResponseBody
	GetErrorMessage() *string
	SetOriginSQLList(v []*ListSQLReviewOriginSQLResponseBodyOriginSQLList) *ListSQLReviewOriginSQLResponseBody
	GetOriginSQLList() []*ListSQLReviewOriginSQLResponseBodyOriginSQLList
	SetRequestId(v string) *ListSQLReviewOriginSQLResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListSQLReviewOriginSQLResponseBody
	GetSuccess() *bool
	SetTotalCount(v int32) *ListSQLReviewOriginSQLResponseBody
	GetTotalCount() *int32
}

type ListSQLReviewOriginSQLResponseBody struct {
	// The error code.
	//
	// example:
	//
	// UnknownError
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message returned if the API call fails.
	//
	// example:
	//
	// UnknownError
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The list of parsed SQL statements.
	OriginSQLList []*ListSQLReviewOriginSQLResponseBodyOriginSQLList `json:"OriginSQLList,omitempty" xml:"OriginSQLList,omitempty" type:"Repeated"`
	// The request ID, which is used to locate logs and troubleshoot issues.
	//
	// example:
	//
	// 0A00863F-6366-5583-9B96-891DC8D8F88A
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - true: The request is successful.
	//
	// - false: The request fails.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The number of SQL statements contained in the file.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListSQLReviewOriginSQLResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListSQLReviewOriginSQLResponseBody) GoString() string {
	return s.String()
}

func (s *ListSQLReviewOriginSQLResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListSQLReviewOriginSQLResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *ListSQLReviewOriginSQLResponseBody) GetOriginSQLList() []*ListSQLReviewOriginSQLResponseBodyOriginSQLList {
	return s.OriginSQLList
}

func (s *ListSQLReviewOriginSQLResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListSQLReviewOriginSQLResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListSQLReviewOriginSQLResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListSQLReviewOriginSQLResponseBody) SetErrorCode(v string) *ListSQLReviewOriginSQLResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListSQLReviewOriginSQLResponseBody) SetErrorMessage(v string) *ListSQLReviewOriginSQLResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *ListSQLReviewOriginSQLResponseBody) SetOriginSQLList(v []*ListSQLReviewOriginSQLResponseBodyOriginSQLList) *ListSQLReviewOriginSQLResponseBody {
	s.OriginSQLList = v
	return s
}

func (s *ListSQLReviewOriginSQLResponseBody) SetRequestId(v string) *ListSQLReviewOriginSQLResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListSQLReviewOriginSQLResponseBody) SetSuccess(v bool) *ListSQLReviewOriginSQLResponseBody {
	s.Success = &v
	return s
}

func (s *ListSQLReviewOriginSQLResponseBody) SetTotalCount(v int32) *ListSQLReviewOriginSQLResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListSQLReviewOriginSQLResponseBody) Validate() error {
	if s.OriginSQLList != nil {
		for _, item := range s.OriginSQLList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListSQLReviewOriginSQLResponseBodyOriginSQLList struct {
	// The check result. Valid values:
	//
	// - **new**: waiting for analysis
	//
	// - **unknown**: parsing exception
	//
	// - **check_not_pass**: check failed
	//
	// - **check_pass**: check passed
	//
	// - **force_pass**: manually approved
	//
	// - **force_not_pass**: manually rejected
	//
	// example:
	//
	// check_pass
	CheckStatus *string `json:"CheckStatus,omitempty" xml:"CheckStatus,omitempty"`
	// The time when the SQL statement was checked.
	//
	// example:
	//
	// 2021-06-09 21:07:00
	CheckedTime *string `json:"CheckedTime,omitempty" xml:"CheckedTime,omitempty"`
	// The ID of the file.
	//
	// example:
	//
	// 858***
	FileId *int64 `json:"FileId,omitempty" xml:"FileId,omitempty"`
	// The name of the file.
	//
	// example:
	//
	// test.sql
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The statistics on SQL review optimization suggestions (JSON character string). Valid values:
	//
	// - **MUST_IMPROVE**: must be improved
	//
	// - **POTENTIAL_ISSUE**: potential issue
	//
	// - **SUGGEST_IMPROVE**: suggested improvement
	//
	// - **USEDMSTOOLKIT**: use lock-free structure change
	//
	// - **USEDMSDML_UNLOCK**: use lock-free data change
	//
	// - **TABLEINDEXSUGGEST**: index recommendation
	//
	// example:
	//
	// {\"SUGGEST_IMPROVE\":2,\"POTENTIAL_ISSUE\":1}
	ReviewSummary *string `json:"ReviewSummary,omitempty" xml:"ReviewSummary,omitempty"`
	// The SQL content in the file.
	//
	// example:
	//
	// CREATE TABLE `test_sql_review_table` (
	//
	//   `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
	//
	//   `gmt_create` datetime NOT NULL,
	//
	//   `name` varchar(256) DEFAULT NULL
	//
	// ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
	SQLContent *string `json:"SQLContent,omitempty" xml:"SQLContent,omitempty"`
	// The ID of the SQL statement.
	//
	// example:
	//
	// 1111
	SQLId *int64 `json:"SQLId,omitempty" xml:"SQLId,omitempty"`
	// The name of the SQL statement.
	//
	// example:
	//
	// getByPk
	SQLName *string `json:"SQLName,omitempty" xml:"SQLName,omitempty"`
	// The key used to query the information about SQL review optimization suggestions. You can call the [GetSQLReviewOptimizeDetail](https://help.aliyun.com/document_detail/465919.html) operation based on this key to obtain the details.
	//
	// example:
	//
	// 6e9a4bc6867a4174a96b23c8b48b****
	SQLReviewQueryKey *string `json:"SQLReviewQueryKey,omitempty" xml:"SQLReviewQueryKey,omitempty"`
	// The value obtained by applying the MD5 hash algorithm to the SQL content.
	//
	// example:
	//
	// c7992dc1b681c6733894aded7834f423
	SqlHash *string `json:"SqlHash,omitempty" xml:"SqlHash,omitempty"`
	// The description of the check result.
	//
	// example:
	//
	// Check passed
	StatusDesc *string `json:"StatusDesc,omitempty" xml:"StatusDesc,omitempty"`
}

func (s ListSQLReviewOriginSQLResponseBodyOriginSQLList) String() string {
	return dara.Prettify(s)
}

func (s ListSQLReviewOriginSQLResponseBodyOriginSQLList) GoString() string {
	return s.String()
}

func (s *ListSQLReviewOriginSQLResponseBodyOriginSQLList) GetCheckStatus() *string {
	return s.CheckStatus
}

func (s *ListSQLReviewOriginSQLResponseBodyOriginSQLList) GetCheckedTime() *string {
	return s.CheckedTime
}

func (s *ListSQLReviewOriginSQLResponseBodyOriginSQLList) GetFileId() *int64 {
	return s.FileId
}

func (s *ListSQLReviewOriginSQLResponseBodyOriginSQLList) GetFileName() *string {
	return s.FileName
}

func (s *ListSQLReviewOriginSQLResponseBodyOriginSQLList) GetReviewSummary() *string {
	return s.ReviewSummary
}

func (s *ListSQLReviewOriginSQLResponseBodyOriginSQLList) GetSQLContent() *string {
	return s.SQLContent
}

func (s *ListSQLReviewOriginSQLResponseBodyOriginSQLList) GetSQLId() *int64 {
	return s.SQLId
}

func (s *ListSQLReviewOriginSQLResponseBodyOriginSQLList) GetSQLName() *string {
	return s.SQLName
}

func (s *ListSQLReviewOriginSQLResponseBodyOriginSQLList) GetSQLReviewQueryKey() *string {
	return s.SQLReviewQueryKey
}

func (s *ListSQLReviewOriginSQLResponseBodyOriginSQLList) GetSqlHash() *string {
	return s.SqlHash
}

func (s *ListSQLReviewOriginSQLResponseBodyOriginSQLList) GetStatusDesc() *string {
	return s.StatusDesc
}

func (s *ListSQLReviewOriginSQLResponseBodyOriginSQLList) SetCheckStatus(v string) *ListSQLReviewOriginSQLResponseBodyOriginSQLList {
	s.CheckStatus = &v
	return s
}

func (s *ListSQLReviewOriginSQLResponseBodyOriginSQLList) SetCheckedTime(v string) *ListSQLReviewOriginSQLResponseBodyOriginSQLList {
	s.CheckedTime = &v
	return s
}

func (s *ListSQLReviewOriginSQLResponseBodyOriginSQLList) SetFileId(v int64) *ListSQLReviewOriginSQLResponseBodyOriginSQLList {
	s.FileId = &v
	return s
}

func (s *ListSQLReviewOriginSQLResponseBodyOriginSQLList) SetFileName(v string) *ListSQLReviewOriginSQLResponseBodyOriginSQLList {
	s.FileName = &v
	return s
}

func (s *ListSQLReviewOriginSQLResponseBodyOriginSQLList) SetReviewSummary(v string) *ListSQLReviewOriginSQLResponseBodyOriginSQLList {
	s.ReviewSummary = &v
	return s
}

func (s *ListSQLReviewOriginSQLResponseBodyOriginSQLList) SetSQLContent(v string) *ListSQLReviewOriginSQLResponseBodyOriginSQLList {
	s.SQLContent = &v
	return s
}

func (s *ListSQLReviewOriginSQLResponseBodyOriginSQLList) SetSQLId(v int64) *ListSQLReviewOriginSQLResponseBodyOriginSQLList {
	s.SQLId = &v
	return s
}

func (s *ListSQLReviewOriginSQLResponseBodyOriginSQLList) SetSQLName(v string) *ListSQLReviewOriginSQLResponseBodyOriginSQLList {
	s.SQLName = &v
	return s
}

func (s *ListSQLReviewOriginSQLResponseBodyOriginSQLList) SetSQLReviewQueryKey(v string) *ListSQLReviewOriginSQLResponseBodyOriginSQLList {
	s.SQLReviewQueryKey = &v
	return s
}

func (s *ListSQLReviewOriginSQLResponseBodyOriginSQLList) SetSqlHash(v string) *ListSQLReviewOriginSQLResponseBodyOriginSQLList {
	s.SqlHash = &v
	return s
}

func (s *ListSQLReviewOriginSQLResponseBodyOriginSQLList) SetStatusDesc(v string) *ListSQLReviewOriginSQLResponseBodyOriginSQLList {
	s.StatusDesc = &v
	return s
}

func (s *ListSQLReviewOriginSQLResponseBodyOriginSQLList) Validate() error {
	return dara.Validate(s)
}
