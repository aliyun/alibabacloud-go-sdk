// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListResponseRuleExecutionLogsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v int64) *ListResponseRuleExecutionLogsRequest
	GetEndTime() *int64
	SetExecutionMode(v string) *ListResponseRuleExecutionLogsRequest
	GetExecutionMode() *string
	SetLang(v string) *ListResponseRuleExecutionLogsRequest
	GetLang() *string
	SetMatchResult(v string) *ListResponseRuleExecutionLogsRequest
	GetMatchResult() *string
	SetMaxResults(v int32) *ListResponseRuleExecutionLogsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListResponseRuleExecutionLogsRequest
	GetNextToken() *string
	SetPageNumber(v int32) *ListResponseRuleExecutionLogsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListResponseRuleExecutionLogsRequest
	GetPageSize() *int32
	SetRegionId(v string) *ListResponseRuleExecutionLogsRequest
	GetRegionId() *string
	SetResponseRuleId(v int64) *ListResponseRuleExecutionLogsRequest
	GetResponseRuleId() *int64
	SetRoleFor(v int64) *ListResponseRuleExecutionLogsRequest
	GetRoleFor() *int64
	SetRoleType(v int32) *ListResponseRuleExecutionLogsRequest
	GetRoleType() *int32
	SetSourceId(v string) *ListResponseRuleExecutionLogsRequest
	GetSourceId() *string
	SetStartTime(v int64) *ListResponseRuleExecutionLogsRequest
	GetStartTime() *int64
}

type ListResponseRuleExecutionLogsRequest struct {
	// The end time of the query, exclusive. Use a UNIX timestamp in milliseconds. The maximum query time span is 31 days.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1767312000000
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The execution mode. If you do not specify this parameter, all modes are queried. Valid values:
	//
	// - **EXECUTE**: Formal execution.
	//
	// - **WATCH**: Records only the evaluation results without executing actions.
	//
	// example:
	//
	// EXECUTE
	ExecutionMode *string `json:"ExecutionMode,omitempty" xml:"ExecutionMode,omitempty"`
	// The language of the response message. Valid values:
	//
	// - **zh**: Chinese (default).
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The match result. If you do not specify this parameter, all results are queried. Valid values:
	//
	// - **MATCHED**: Matched.
	//
	// - **NOT_MATCHED**: Not matched.
	//
	// - **UNKNOWN**: Unknown.
	//
	// - **ERROR**: Evaluation error.
	//
	// example:
	//
	// NOT_MATCHED
	MatchResult *string `json:"MatchResult,omitempty" xml:"MatchResult,omitempty"`
	// A compatibility field. You do not need to specify this parameter. The number of entries per page is specified by PageSize.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// A compatibility field. You do not need to specify this parameter. Use PageNumber to specify the page number.
	//
	// example:
	//
	// AAAAAUqc****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The page number. Valid values: 1 to 100. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Valid values: 1 to 50. Default value: 20.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The region where the data management center is located. Valid values:
	//
	// - **cn-hangzhou**: Assets in the Chinese mainland and Hong Kong (China).
	//
	// - **ap-southeast-1**: Assets outside China.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the automatic response rule.
	//
	// This parameter is required.
	//
	// example:
	//
	// 100001
	ResponseRuleId *int64 `json:"ResponseRuleId,omitempty" xml:"ResponseRuleId,omitempty"`
	// The ID of the member accounts specified when an administrator views member data.
	//
	// example:
	//
	// 113091674488****
	RoleFor *int64 `json:"RoleFor,omitempty" xml:"RoleFor,omitempty"`
	// The view type. Valid values:
	//
	// - **0**: The current Alibaba Cloud account.
	//
	// - **1**: All accounts in the enterprise.
	//
	// example:
	//
	// 1
	RoleType *int32 `json:"RoleType,omitempty" xml:"RoleType,omitempty"`
	// The alert ID or event ID. The maximum length is 256 characters.
	//
	// example:
	//
	// siem_0123456789abcdef0123456789abcdef
	SourceId *string `json:"SourceId,omitempty" xml:"SourceId,omitempty"`
	// The start time of the query, inclusive. Use a UNIX timestamp in milliseconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1767225600000
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s ListResponseRuleExecutionLogsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListResponseRuleExecutionLogsRequest) GoString() string {
	return s.String()
}

func (s *ListResponseRuleExecutionLogsRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *ListResponseRuleExecutionLogsRequest) GetExecutionMode() *string {
	return s.ExecutionMode
}

func (s *ListResponseRuleExecutionLogsRequest) GetLang() *string {
	return s.Lang
}

func (s *ListResponseRuleExecutionLogsRequest) GetMatchResult() *string {
	return s.MatchResult
}

func (s *ListResponseRuleExecutionLogsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListResponseRuleExecutionLogsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListResponseRuleExecutionLogsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListResponseRuleExecutionLogsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListResponseRuleExecutionLogsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ListResponseRuleExecutionLogsRequest) GetResponseRuleId() *int64 {
	return s.ResponseRuleId
}

func (s *ListResponseRuleExecutionLogsRequest) GetRoleFor() *int64 {
	return s.RoleFor
}

func (s *ListResponseRuleExecutionLogsRequest) GetRoleType() *int32 {
	return s.RoleType
}

func (s *ListResponseRuleExecutionLogsRequest) GetSourceId() *string {
	return s.SourceId
}

func (s *ListResponseRuleExecutionLogsRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *ListResponseRuleExecutionLogsRequest) SetEndTime(v int64) *ListResponseRuleExecutionLogsRequest {
	s.EndTime = &v
	return s
}

func (s *ListResponseRuleExecutionLogsRequest) SetExecutionMode(v string) *ListResponseRuleExecutionLogsRequest {
	s.ExecutionMode = &v
	return s
}

func (s *ListResponseRuleExecutionLogsRequest) SetLang(v string) *ListResponseRuleExecutionLogsRequest {
	s.Lang = &v
	return s
}

func (s *ListResponseRuleExecutionLogsRequest) SetMatchResult(v string) *ListResponseRuleExecutionLogsRequest {
	s.MatchResult = &v
	return s
}

func (s *ListResponseRuleExecutionLogsRequest) SetMaxResults(v int32) *ListResponseRuleExecutionLogsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListResponseRuleExecutionLogsRequest) SetNextToken(v string) *ListResponseRuleExecutionLogsRequest {
	s.NextToken = &v
	return s
}

func (s *ListResponseRuleExecutionLogsRequest) SetPageNumber(v int32) *ListResponseRuleExecutionLogsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListResponseRuleExecutionLogsRequest) SetPageSize(v int32) *ListResponseRuleExecutionLogsRequest {
	s.PageSize = &v
	return s
}

func (s *ListResponseRuleExecutionLogsRequest) SetRegionId(v string) *ListResponseRuleExecutionLogsRequest {
	s.RegionId = &v
	return s
}

func (s *ListResponseRuleExecutionLogsRequest) SetResponseRuleId(v int64) *ListResponseRuleExecutionLogsRequest {
	s.ResponseRuleId = &v
	return s
}

func (s *ListResponseRuleExecutionLogsRequest) SetRoleFor(v int64) *ListResponseRuleExecutionLogsRequest {
	s.RoleFor = &v
	return s
}

func (s *ListResponseRuleExecutionLogsRequest) SetRoleType(v int32) *ListResponseRuleExecutionLogsRequest {
	s.RoleType = &v
	return s
}

func (s *ListResponseRuleExecutionLogsRequest) SetSourceId(v string) *ListResponseRuleExecutionLogsRequest {
	s.SourceId = &v
	return s
}

func (s *ListResponseRuleExecutionLogsRequest) SetStartTime(v int64) *ListResponseRuleExecutionLogsRequest {
	s.StartTime = &v
	return s
}

func (s *ListResponseRuleExecutionLogsRequest) Validate() error {
	return dara.Validate(s)
}
