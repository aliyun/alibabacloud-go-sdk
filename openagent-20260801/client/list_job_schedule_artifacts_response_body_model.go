// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListJobScheduleArtifactsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListJobScheduleArtifactsResponseBodyData) *ListJobScheduleArtifactsResponseBody
	GetData() *ListJobScheduleArtifactsResponseBodyData
	SetErrorCode(v string) *ListJobScheduleArtifactsResponseBody
	GetErrorCode() *string
	SetHttpStatusCode(v int) *ListJobScheduleArtifactsResponseBody
	GetHttpStatusCode() *int
	SetMessage(v string) *ListJobScheduleArtifactsResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListJobScheduleArtifactsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListJobScheduleArtifactsResponseBody
	GetSuccess() *bool
}

type ListJobScheduleArtifactsResponseBody struct {
	// The paging list and statistics of artifacts for the specified scheduled task.
	//
	// This parameter is required.
	Data *ListJobScheduleArtifactsResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s ListJobScheduleArtifactsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListJobScheduleArtifactsResponseBody) GoString() string {
	return s.String()
}

func (s *ListJobScheduleArtifactsResponseBody) GetData() *ListJobScheduleArtifactsResponseBodyData {
	return s.Data
}

func (s *ListJobScheduleArtifactsResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListJobScheduleArtifactsResponseBody) GetHttpStatusCode() *int {
	return s.HttpStatusCode
}

func (s *ListJobScheduleArtifactsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListJobScheduleArtifactsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListJobScheduleArtifactsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListJobScheduleArtifactsResponseBody) SetData(v *ListJobScheduleArtifactsResponseBodyData) *ListJobScheduleArtifactsResponseBody {
	s.Data = v
	return s
}

func (s *ListJobScheduleArtifactsResponseBody) SetErrorCode(v string) *ListJobScheduleArtifactsResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListJobScheduleArtifactsResponseBody) SetHttpStatusCode(v int) *ListJobScheduleArtifactsResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListJobScheduleArtifactsResponseBody) SetMessage(v string) *ListJobScheduleArtifactsResponseBody {
	s.Message = &v
	return s
}

func (s *ListJobScheduleArtifactsResponseBody) SetRequestId(v string) *ListJobScheduleArtifactsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListJobScheduleArtifactsResponseBody) SetSuccess(v bool) *ListJobScheduleArtifactsResponseBody {
	s.Success = &v
	return s
}

func (s *ListJobScheduleArtifactsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListJobScheduleArtifactsResponseBodyData struct {
	// The list of artifact file records, sorted in descending order by file modification time and record ID.
	//
	// This parameter is required.
	Items []*ListJobScheduleArtifactsResponseBodyDataItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The maximum number of records per page that takes effect for this query.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination cursor for the next page. If the last page is reached or the result is empty, null is returned.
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
	// The total number of artifacts that match the current filter conditions.
	//
	// This parameter is required.
	//
	// example:
	//
	// 42
	Total *int64 `json:"total,omitempty" xml:"total,omitempty"`
}

func (s ListJobScheduleArtifactsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListJobScheduleArtifactsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListJobScheduleArtifactsResponseBodyData) GetItems() []*ListJobScheduleArtifactsResponseBodyDataItems {
	return s.Items
}

func (s *ListJobScheduleArtifactsResponseBodyData) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListJobScheduleArtifactsResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *ListJobScheduleArtifactsResponseBodyData) GetTotal() *int64 {
	return s.Total
}

func (s *ListJobScheduleArtifactsResponseBodyData) SetItems(v []*ListJobScheduleArtifactsResponseBodyDataItems) *ListJobScheduleArtifactsResponseBodyData {
	s.Items = v
	return s
}

func (s *ListJobScheduleArtifactsResponseBodyData) SetMaxResults(v int32) *ListJobScheduleArtifactsResponseBodyData {
	s.MaxResults = &v
	return s
}

func (s *ListJobScheduleArtifactsResponseBodyData) SetNextToken(v string) *ListJobScheduleArtifactsResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *ListJobScheduleArtifactsResponseBodyData) SetTotal(v int64) *ListJobScheduleArtifactsResponseBodyData {
	s.Total = &v
	return s
}

func (s *ListJobScheduleArtifactsResponseBodyData) Validate() error {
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

type ListJobScheduleArtifactsResponseBodyDataItems struct {
	// The file type of the artifact. Valid values: image (images), document (documents), spreadsheet (spreadsheets), ppt (presentations), html (web pages), code (code files), and other (others).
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
	// The ID of the scheduled task execution instance that generated the artifact.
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
	// The ID of the scheduled task to which the artifact belongs.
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
	// The last modification time of the artifact file, in ISO 8601 format with millisecond precision in UTC.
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
	// The current name of the scheduled task to which the artifact belongs. If the name is empty, null is returned.
	//
	// This parameter is required.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// Daily cloud resource inspection
	SourceName *string `json:"sourceName,omitempty" xml:"sourceName,omitempty"`
	// The source type of the artifact. Valid values: CONVERSATION (regular conversation) and SCHEDULED_TASK (scheduled task). This operation always returns SCHEDULED_TASK.
	//
	// This parameter is required.
	//
	// example:
	//
	// SCHEDULED_TASK
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
}

func (s ListJobScheduleArtifactsResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s ListJobScheduleArtifactsResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *ListJobScheduleArtifactsResponseBodyDataItems) GetFileType() *string {
	return s.FileType
}

func (s *ListJobScheduleArtifactsResponseBodyDataItems) GetId() *string {
	return s.Id
}

func (s *ListJobScheduleArtifactsResponseBodyDataItems) GetJobExecutionId() *string {
	return s.JobExecutionId
}

func (s *ListJobScheduleArtifactsResponseBodyDataItems) GetJobScheduleId() *string {
	return s.JobScheduleId
}

func (s *ListJobScheduleArtifactsResponseBodyDataItems) GetModifiedAt() *string {
	return s.ModifiedAt
}

func (s *ListJobScheduleArtifactsResponseBodyDataItems) GetName() *string {
	return s.Name
}

func (s *ListJobScheduleArtifactsResponseBodyDataItems) GetPath() *string {
	return s.Path
}

func (s *ListJobScheduleArtifactsResponseBodyDataItems) GetSourceName() *string {
	return s.SourceName
}

func (s *ListJobScheduleArtifactsResponseBodyDataItems) GetSourceType() *string {
	return s.SourceType
}

func (s *ListJobScheduleArtifactsResponseBodyDataItems) SetFileType(v string) *ListJobScheduleArtifactsResponseBodyDataItems {
	s.FileType = &v
	return s
}

func (s *ListJobScheduleArtifactsResponseBodyDataItems) SetId(v string) *ListJobScheduleArtifactsResponseBodyDataItems {
	s.Id = &v
	return s
}

func (s *ListJobScheduleArtifactsResponseBodyDataItems) SetJobExecutionId(v string) *ListJobScheduleArtifactsResponseBodyDataItems {
	s.JobExecutionId = &v
	return s
}

func (s *ListJobScheduleArtifactsResponseBodyDataItems) SetJobScheduleId(v string) *ListJobScheduleArtifactsResponseBodyDataItems {
	s.JobScheduleId = &v
	return s
}

func (s *ListJobScheduleArtifactsResponseBodyDataItems) SetModifiedAt(v string) *ListJobScheduleArtifactsResponseBodyDataItems {
	s.ModifiedAt = &v
	return s
}

func (s *ListJobScheduleArtifactsResponseBodyDataItems) SetName(v string) *ListJobScheduleArtifactsResponseBodyDataItems {
	s.Name = &v
	return s
}

func (s *ListJobScheduleArtifactsResponseBodyDataItems) SetPath(v string) *ListJobScheduleArtifactsResponseBodyDataItems {
	s.Path = &v
	return s
}

func (s *ListJobScheduleArtifactsResponseBodyDataItems) SetSourceName(v string) *ListJobScheduleArtifactsResponseBodyDataItems {
	s.SourceName = &v
	return s
}

func (s *ListJobScheduleArtifactsResponseBodyDataItems) SetSourceType(v string) *ListJobScheduleArtifactsResponseBodyDataItems {
	s.SourceType = &v
	return s
}

func (s *ListJobScheduleArtifactsResponseBodyDataItems) Validate() error {
	return dara.Validate(s)
}
