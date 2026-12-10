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
	SetErrorMsg(v string) *ListArtifactsResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListArtifactsResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListArtifactsResponseBody
	GetRequestId() *string
}

type ListArtifactsResponseBody struct {
	// The artifact list and pagination information.
	Data *ListArtifactsResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code. This field is not returned if the call is successful. If the call fails, a specific error code is returned to help identify the cause of the error.
	//
	// example:
	//
	// InvalidParameter
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. This field is not returned if the call is successful. If the call fails, a human-readable error description is returned.
	//
	// example:
	//
	// The specified parameter is invalid.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The business status code. This field is not returned if the call is successful. If the call fails, the corresponding HTTP error code is returned, such as 400, 403, 404, or 500.
	//
	// example:
	//
	// 400
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The request ID, which uniquely identifies the request. You can use this ID for troubleshooting and log correlation.
	//
	// example:
	//
	// A3F5B7C9-1D2E-4F6A-8B9C-0D1E2F3A4B5C
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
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

func (s *ListArtifactsResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListArtifactsResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListArtifactsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListArtifactsResponseBody) SetData(v *ListArtifactsResponseBodyData) *ListArtifactsResponseBody {
	s.Data = v
	return s
}

func (s *ListArtifactsResponseBody) SetErrorCode(v string) *ListArtifactsResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListArtifactsResponseBody) SetErrorMsg(v string) *ListArtifactsResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListArtifactsResponseBody) SetHttpCode(v int32) *ListArtifactsResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListArtifactsResponseBody) SetRequestId(v string) *ListArtifactsResponseBody {
	s.RequestId = &v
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
	// The list of artifacts.
	Artifacts []*ListArtifactsResponseBodyDataArtifacts `json:"artifacts,omitempty" xml:"artifacts,omitempty" type:"Repeated"`
	// The maximum number of entries to return for the current request.
	//
	// example:
	//
	// 50
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token for the next page. An empty string indicates that no more data is available.
	//
	// example:
	//
	// eyJvZmZzZXQiOjUwfQ==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The UTF-8 body of the corresponding HTML or Markdown file returned when reportPath is specified. The maximum size of a single file is 1 MiB.
	//
	// example:
	//
	// # SQL AI Tuning Optimization Daily Report\n\nCheck SQL jobs that consume a large amount of resources
	ReportContent *string `json:"reportContent,omitempty" xml:"reportContent,omitempty"`
	// Indicates whether the shared read permissions of the main account system task are used.
	SharedSystemTask *bool `json:"sharedSystemTask,omitempty" xml:"sharedSystemTask,omitempty"`
}

func (s ListArtifactsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListArtifactsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListArtifactsResponseBodyData) GetArtifacts() []*ListArtifactsResponseBodyDataArtifacts {
	return s.Artifacts
}

func (s *ListArtifactsResponseBodyData) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListArtifactsResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *ListArtifactsResponseBodyData) GetReportContent() *string {
	return s.ReportContent
}

func (s *ListArtifactsResponseBodyData) GetSharedSystemTask() *bool {
	return s.SharedSystemTask
}

func (s *ListArtifactsResponseBodyData) SetArtifacts(v []*ListArtifactsResponseBodyDataArtifacts) *ListArtifactsResponseBodyData {
	s.Artifacts = v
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

func (s *ListArtifactsResponseBodyData) SetReportContent(v string) *ListArtifactsResponseBodyData {
	s.ReportContent = &v
	return s
}

func (s *ListArtifactsResponseBodyData) SetSharedSystemTask(v bool) *ListArtifactsResponseBodyData {
	s.SharedSystemTask = &v
	return s
}

func (s *ListArtifactsResponseBodyData) Validate() error {
	if s.Artifacts != nil {
		for _, item := range s.Artifacts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListArtifactsResponseBodyDataArtifacts struct {
	// The artifact ID, which uniquely identifies an analysis artifact.
	//
	// example:
	//
	// 01J5ZKQ8M7N2P4R6T8V0W2X4Y6
	ArtifactId *string `json:"artifactId,omitempty" xml:"artifactId,omitempty"`
	// The MIME type of the artifact content, such as text/markdown, text/csv, or application/json.
	//
	// example:
	//
	// text/markdown
	ContentType *string `json:"contentType,omitempty" xml:"contentType,omitempty"`
	// The ID of the conversation in which the artifact was generated.
	//
	// example:
	//
	// 123456789012****#cn-shanghai#1ee04bea-0488-46b6-b85b-827e3cd37e55
	ConversationId *string `json:"conversationId,omitempty" xml:"conversationId,omitempty"`
	// The title of the conversation in which the artifact was generated.
	//
	// example:
	//
	// Sales Trend Analysis for the Last 30 Days
	ConversationTitle *string `json:"conversationTitle,omitempty" xml:"conversationTitle,omitempty"`
	// The time when the artifact was created. The time is displayed in UTC and follows the RFC 3339 format, such as 2026-08-27T08:53:38.000Z.
	//
	// example:
	//
	// 2026-08-27T08:53:38.000Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The metadata of the artifact. The content varies based on the artifact type.
	//
	// example:
	//
	// {"bytes":20480,"sha256":"a1b2c3d4e5f60718293a4b5c6d7e8f90123456789abcdef0123456789abcdef0","verified":true,"runId":"9f8e7d6c5b4a39281706f5e4d3c2b1a0","projectName":"odps_project"}
	Metadata map[string]interface{} `json:"metadata,omitempty" xml:"metadata,omitempty"`
	// The relative storage path of the artifact file, which is used to retrieve the artifact content.
	//
	// example:
	//
	// reports/sales-trend-analysis.md
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// The title of the artifact.
	//
	// example:
	//
	// Sales Trend Analysis Report for the Last 30 Days
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
	// The artifact type. Valid values: dataset, table, chart, dashboard, report, sql, python, maxframe, and udf.
	//
	// example:
	//
	// report
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The time when the artifact was last updated. The time is displayed in UTC and follows the RFC 3339 format, such as 2026-08-27T08:53:38.000Z.
	//
	// example:
	//
	// 2026-08-27T08:53:38.000Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
}

func (s ListArtifactsResponseBodyDataArtifacts) String() string {
	return dara.Prettify(s)
}

func (s ListArtifactsResponseBodyDataArtifacts) GoString() string {
	return s.String()
}

func (s *ListArtifactsResponseBodyDataArtifacts) GetArtifactId() *string {
	return s.ArtifactId
}

func (s *ListArtifactsResponseBodyDataArtifacts) GetContentType() *string {
	return s.ContentType
}

func (s *ListArtifactsResponseBodyDataArtifacts) GetConversationId() *string {
	return s.ConversationId
}

func (s *ListArtifactsResponseBodyDataArtifacts) GetConversationTitle() *string {
	return s.ConversationTitle
}

func (s *ListArtifactsResponseBodyDataArtifacts) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *ListArtifactsResponseBodyDataArtifacts) GetMetadata() map[string]interface{} {
	return s.Metadata
}

func (s *ListArtifactsResponseBodyDataArtifacts) GetPath() *string {
	return s.Path
}

func (s *ListArtifactsResponseBodyDataArtifacts) GetTitle() *string {
	return s.Title
}

func (s *ListArtifactsResponseBodyDataArtifacts) GetType() *string {
	return s.Type
}

func (s *ListArtifactsResponseBodyDataArtifacts) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *ListArtifactsResponseBodyDataArtifacts) SetArtifactId(v string) *ListArtifactsResponseBodyDataArtifacts {
	s.ArtifactId = &v
	return s
}

func (s *ListArtifactsResponseBodyDataArtifacts) SetContentType(v string) *ListArtifactsResponseBodyDataArtifacts {
	s.ContentType = &v
	return s
}

func (s *ListArtifactsResponseBodyDataArtifacts) SetConversationId(v string) *ListArtifactsResponseBodyDataArtifacts {
	s.ConversationId = &v
	return s
}

func (s *ListArtifactsResponseBodyDataArtifacts) SetConversationTitle(v string) *ListArtifactsResponseBodyDataArtifacts {
	s.ConversationTitle = &v
	return s
}

func (s *ListArtifactsResponseBodyDataArtifacts) SetCreatedAt(v string) *ListArtifactsResponseBodyDataArtifacts {
	s.CreatedAt = &v
	return s
}

func (s *ListArtifactsResponseBodyDataArtifacts) SetMetadata(v map[string]interface{}) *ListArtifactsResponseBodyDataArtifacts {
	s.Metadata = v
	return s
}

func (s *ListArtifactsResponseBodyDataArtifacts) SetPath(v string) *ListArtifactsResponseBodyDataArtifacts {
	s.Path = &v
	return s
}

func (s *ListArtifactsResponseBodyDataArtifacts) SetTitle(v string) *ListArtifactsResponseBodyDataArtifacts {
	s.Title = &v
	return s
}

func (s *ListArtifactsResponseBodyDataArtifacts) SetType(v string) *ListArtifactsResponseBodyDataArtifacts {
	s.Type = &v
	return s
}

func (s *ListArtifactsResponseBodyDataArtifacts) SetUpdatedAt(v string) *ListArtifactsResponseBodyDataArtifacts {
	s.UpdatedAt = &v
	return s
}

func (s *ListArtifactsResponseBodyDataArtifacts) Validate() error {
	return dara.Validate(s)
}
