// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListArtifactsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListArtifactsResponseBodyData) *ListArtifactsResponseBody
	GetData() *ListArtifactsResponseBodyData
	SetErrorCode(v string) *ListArtifactsResponseBody
	GetErrorCode() *string
	SetHttpStatusCode(v int) *ListArtifactsResponseBody
	GetHttpStatusCode() *int
	SetMessage(v string) *ListArtifactsResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListArtifactsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListArtifactsResponseBody
	GetSuccess() *bool
}

type ListArtifactsResponseBody struct {
	// The paging list and statistics information of regular session artifacts.
	//
	// This parameter is required.
	Data *ListArtifactsResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The business error code. This field is not returned if the request is successful.
	//
	// example:
	//
	// InvalidParameter
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The HTTP status code. This field is not returned if the request is successful.
	//
	// example:
	//
	// 400
	HttpStatusCode *int `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The error message. This field is not returned if the request is successful.
	//
	// example:
	//
	// The request parameters are invalid
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID, which is used to locate and troubleshoot issues.
	//
	// This parameter is required.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful. A value of true indicates success.
	//
	// This parameter is required.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s ListArtifactsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListArtifactsResponseBody) GoString() string {
	return s.String()
}

func (s *ListArtifactsResponseBody) GetData() *ListArtifactsResponseBodyData {
	return s.Data
}

func (s *ListArtifactsResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListArtifactsResponseBody) GetHttpStatusCode() *int {
	return s.HttpStatusCode
}

func (s *ListArtifactsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListArtifactsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListArtifactsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListArtifactsResponseBody) SetData(v *ListArtifactsResponseBodyData) *ListArtifactsResponseBody {
	s.Data = v
	return s
}

func (s *ListArtifactsResponseBody) SetErrorCode(v string) *ListArtifactsResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListArtifactsResponseBody) SetHttpStatusCode(v int) *ListArtifactsResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListArtifactsResponseBody) SetMessage(v string) *ListArtifactsResponseBody {
	s.Message = &v
	return s
}

func (s *ListArtifactsResponseBody) SetRequestId(v string) *ListArtifactsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListArtifactsResponseBody) SetSuccess(v bool) *ListArtifactsResponseBody {
	s.Success = &v
	return s
}

func (s *ListArtifactsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListArtifactsResponseBodyData struct {
	// The list of artifact file records, sorted in descending order by file modification time and record ID.
	//
	// This parameter is required.
	Items []*ListArtifactsResponseBodyDataItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The maximum number of records per page that takes effect for this query.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination cursor for the next page. Returns null if the last page is reached or the result is empty.
	//
	// This parameter is required.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// eyJ2IjoyLCJpZCI6MTIzNDV9
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The total number of artifacts that meet the current filter conditions.
	//
	// This parameter is required.
	//
	// example:
	//
	// 42
	Total *int64 `json:"total,omitempty" xml:"total,omitempty"`
}

func (s ListArtifactsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListArtifactsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListArtifactsResponseBodyData) GetItems() []*ListArtifactsResponseBodyDataItems {
	return s.Items
}

func (s *ListArtifactsResponseBodyData) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListArtifactsResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *ListArtifactsResponseBodyData) GetTotal() *int64 {
	return s.Total
}

func (s *ListArtifactsResponseBodyData) SetItems(v []*ListArtifactsResponseBodyDataItems) *ListArtifactsResponseBodyData {
	s.Items = v
	return s
}

func (s *ListArtifactsResponseBodyData) SetMaxResults(v int32) *ListArtifactsResponseBodyData {
	s.MaxResults = &v
	return s
}

func (s *ListArtifactsResponseBodyData) SetNextToken(v string) *ListArtifactsResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *ListArtifactsResponseBodyData) SetTotal(v int64) *ListArtifactsResponseBodyData {
	s.Total = &v
	return s
}

func (s *ListArtifactsResponseBodyData) Validate() error {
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

type ListArtifactsResponseBodyDataItems struct {
	// The type of the artifact file. Valid values: image (images), document (documents), spreadsheet (spreadsheets), ppt (presentations), html (web pages), code (code), and other (others).
	//
	// This parameter is required.
	//
	// example:
	//
	// document
	FileType *string `json:"fileType,omitempty" xml:"fileType,omitempty"`
	// The unique identifier of the artifact record, which is a decimal numeric string.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12345
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The ID of the associated scheduled task execution instance. This value is always null for regular session artifacts.
	//
	// This parameter is required.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// ste_0123456789abcdef0123456789abcdef
	JobExecutionId *string `json:"jobExecutionId,omitempty" xml:"jobExecutionId,omitempty"`
	// The ID of the associated scheduled task. This value is always null for regular session artifacts.
	//
	// This parameter is required.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// st_0123456789abcdef0123456789abcdef
	JobScheduleId *string `json:"jobScheduleId,omitempty" xml:"jobScheduleId,omitempty"`
	// The last modification time of the artifact file, in ISO 8601 format with millisecond precision (UTC).
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-01-01T02:10:00.000Z
	ModifiedAt *string `json:"modifiedAt,omitempty" xml:"modifiedAt,omitempty"`
	// The actual file name of the artifact.
	//
	// This parameter is required.
	//
	// example:
	//
	// report.pdf
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The relative path of the artifact file in the workspace. The original case is preserved.
	//
	// This parameter is required.
	//
	// example:
	//
	// outputs/report.pdf
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// The ID of the session to which the artifact belongs. You can use this ID together with path to call GetWorkspaceFileUrl and obtain a temporary download URL.
	//
	// This parameter is required.
	//
	// example:
	//
	// session_example_001
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// The current title of the session to which the artifact belongs. Returns null if the session is unnamed or if the title retrieval times out or is unreachable.
	//
	// This parameter is required.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// Monthly resource inspection analysis
	SourceName *string `json:"sourceName,omitempty" xml:"sourceName,omitempty"`
	// The source type of the artifact. Valid values: CONVERSATION (regular session) and SCHEDULED_TASK (scheduled task). This operation always returns CONVERSATION.
	//
	// This parameter is required.
	//
	// example:
	//
	// CONVERSATION
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
}

func (s ListArtifactsResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s ListArtifactsResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *ListArtifactsResponseBodyDataItems) GetFileType() *string {
	return s.FileType
}

func (s *ListArtifactsResponseBodyDataItems) GetId() *string {
	return s.Id
}

func (s *ListArtifactsResponseBodyDataItems) GetJobExecutionId() *string {
	return s.JobExecutionId
}

func (s *ListArtifactsResponseBodyDataItems) GetJobScheduleId() *string {
	return s.JobScheduleId
}

func (s *ListArtifactsResponseBodyDataItems) GetModifiedAt() *string {
	return s.ModifiedAt
}

func (s *ListArtifactsResponseBodyDataItems) GetName() *string {
	return s.Name
}

func (s *ListArtifactsResponseBodyDataItems) GetPath() *string {
	return s.Path
}

func (s *ListArtifactsResponseBodyDataItems) GetSessionId() *string {
	return s.SessionId
}

func (s *ListArtifactsResponseBodyDataItems) GetSourceName() *string {
	return s.SourceName
}

func (s *ListArtifactsResponseBodyDataItems) GetSourceType() *string {
	return s.SourceType
}

func (s *ListArtifactsResponseBodyDataItems) SetFileType(v string) *ListArtifactsResponseBodyDataItems {
	s.FileType = &v
	return s
}

func (s *ListArtifactsResponseBodyDataItems) SetId(v string) *ListArtifactsResponseBodyDataItems {
	s.Id = &v
	return s
}

func (s *ListArtifactsResponseBodyDataItems) SetJobExecutionId(v string) *ListArtifactsResponseBodyDataItems {
	s.JobExecutionId = &v
	return s
}

func (s *ListArtifactsResponseBodyDataItems) SetJobScheduleId(v string) *ListArtifactsResponseBodyDataItems {
	s.JobScheduleId = &v
	return s
}

func (s *ListArtifactsResponseBodyDataItems) SetModifiedAt(v string) *ListArtifactsResponseBodyDataItems {
	s.ModifiedAt = &v
	return s
}

func (s *ListArtifactsResponseBodyDataItems) SetName(v string) *ListArtifactsResponseBodyDataItems {
	s.Name = &v
	return s
}

func (s *ListArtifactsResponseBodyDataItems) SetPath(v string) *ListArtifactsResponseBodyDataItems {
	s.Path = &v
	return s
}

func (s *ListArtifactsResponseBodyDataItems) SetSessionId(v string) *ListArtifactsResponseBodyDataItems {
	s.SessionId = &v
	return s
}

func (s *ListArtifactsResponseBodyDataItems) SetSourceName(v string) *ListArtifactsResponseBodyDataItems {
	s.SourceName = &v
	return s
}

func (s *ListArtifactsResponseBodyDataItems) SetSourceType(v string) *ListArtifactsResponseBodyDataItems {
	s.SourceType = &v
	return s
}

func (s *ListArtifactsResponseBodyDataItems) Validate() error {
	return dara.Validate(s)
}
