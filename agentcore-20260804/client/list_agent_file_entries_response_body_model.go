// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentFileEntriesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListAgentFileEntriesResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *ListAgentFileEntriesResponseBody
	GetHttpStatusCode() *int32
	SetItems(v []*ListAgentFileEntriesResponseBodyItems) *ListAgentFileEntriesResponseBody
	GetItems() []*ListAgentFileEntriesResponseBodyItems
	SetMaxResults(v int32) *ListAgentFileEntriesResponseBody
	GetMaxResults() *int32
	SetMessage(v string) *ListAgentFileEntriesResponseBody
	GetMessage() *string
	SetNextToken(v string) *ListAgentFileEntriesResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListAgentFileEntriesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListAgentFileEntriesResponseBody
	GetSuccess() *bool
	SetTotalCount(v int32) *ListAgentFileEntriesResponseBody
	GetTotalCount() *int32
}

type ListAgentFileEntriesResponseBody struct {
	// The business result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The HTTP status code returned by the operation.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The items on the current page that meet the conditions, including only the direct children of the current directory.
	Items []*ListAgentFileEntriesResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The actual number of items per page.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The result description of the call.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The token for the next page. This parameter is empty for the last page.
	//
	// example:
	//
	// page-token-02
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The unique identifier of the request, which can be used to locate the call record.
	//
	// example:
	//
	// req-example
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the call was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
	// The total number of direct children in the current directory that meet the filter conditions.
	//
	// example:
	//
	// 21
	TotalCount *int32 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListAgentFileEntriesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAgentFileEntriesResponseBody) GoString() string {
	return s.String()
}

func (s *ListAgentFileEntriesResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListAgentFileEntriesResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListAgentFileEntriesResponseBody) GetItems() []*ListAgentFileEntriesResponseBodyItems {
	return s.Items
}

func (s *ListAgentFileEntriesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAgentFileEntriesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListAgentFileEntriesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAgentFileEntriesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAgentFileEntriesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListAgentFileEntriesResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListAgentFileEntriesResponseBody) SetCode(v string) *ListAgentFileEntriesResponseBody {
	s.Code = &v
	return s
}

func (s *ListAgentFileEntriesResponseBody) SetHttpStatusCode(v int32) *ListAgentFileEntriesResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListAgentFileEntriesResponseBody) SetItems(v []*ListAgentFileEntriesResponseBodyItems) *ListAgentFileEntriesResponseBody {
	s.Items = v
	return s
}

func (s *ListAgentFileEntriesResponseBody) SetMaxResults(v int32) *ListAgentFileEntriesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListAgentFileEntriesResponseBody) SetMessage(v string) *ListAgentFileEntriesResponseBody {
	s.Message = &v
	return s
}

func (s *ListAgentFileEntriesResponseBody) SetNextToken(v string) *ListAgentFileEntriesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListAgentFileEntriesResponseBody) SetRequestId(v string) *ListAgentFileEntriesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAgentFileEntriesResponseBody) SetSuccess(v bool) *ListAgentFileEntriesResponseBody {
	s.Success = &v
	return s
}

func (s *ListAgentFileEntriesResponseBody) SetTotalCount(v int32) *ListAgentFileEntriesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListAgentFileEntriesResponseBody) Validate() error {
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

type ListAgentFileEntriesResponseBodyItems struct {
	// The item type. Valid values:
	//
	// - FILE: File.
	//
	// - DIRECTORY: Directory.
	//
	// example:
	//
	// FILE
	Kind *string `json:"kind,omitempty" xml:"kind,omitempty"`
	// The time when the item was last modified, in RFC 3339 format.
	//
	// example:
	//
	// 2026-11-30T01:00:00Z
	LastModified *string `json:"lastModified,omitempty" xml:"lastModified,omitempty"`
	// The display name of the item.
	//
	// example:
	//
	// notes.txt
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The path of the item in the selected file space. Directory paths end with /.
	//
	// example:
	//
	// /data/notes.txt
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// Specifies whether the file supports text preview.
	//
	// example:
	//
	// true
	Previewable *bool `json:"previewable,omitempty" xml:"previewable,omitempty"`
	// The size of the file, in bytes.
	//
	// example:
	//
	// 256
	SizeBytes *int64 `json:"sizeBytes,omitempty" xml:"sizeBytes,omitempty"`
}

func (s ListAgentFileEntriesResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListAgentFileEntriesResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListAgentFileEntriesResponseBodyItems) GetKind() *string {
	return s.Kind
}

func (s *ListAgentFileEntriesResponseBodyItems) GetLastModified() *string {
	return s.LastModified
}

func (s *ListAgentFileEntriesResponseBodyItems) GetName() *string {
	return s.Name
}

func (s *ListAgentFileEntriesResponseBodyItems) GetPath() *string {
	return s.Path
}

func (s *ListAgentFileEntriesResponseBodyItems) GetPreviewable() *bool {
	return s.Previewable
}

func (s *ListAgentFileEntriesResponseBodyItems) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *ListAgentFileEntriesResponseBodyItems) SetKind(v string) *ListAgentFileEntriesResponseBodyItems {
	s.Kind = &v
	return s
}

func (s *ListAgentFileEntriesResponseBodyItems) SetLastModified(v string) *ListAgentFileEntriesResponseBodyItems {
	s.LastModified = &v
	return s
}

func (s *ListAgentFileEntriesResponseBodyItems) SetName(v string) *ListAgentFileEntriesResponseBodyItems {
	s.Name = &v
	return s
}

func (s *ListAgentFileEntriesResponseBodyItems) SetPath(v string) *ListAgentFileEntriesResponseBodyItems {
	s.Path = &v
	return s
}

func (s *ListAgentFileEntriesResponseBodyItems) SetPreviewable(v bool) *ListAgentFileEntriesResponseBodyItems {
	s.Previewable = &v
	return s
}

func (s *ListAgentFileEntriesResponseBodyItems) SetSizeBytes(v int64) *ListAgentFileEntriesResponseBodyItems {
	s.SizeBytes = &v
	return s
}

func (s *ListAgentFileEntriesResponseBodyItems) Validate() error {
	return dara.Validate(s)
}
