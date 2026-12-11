// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPipelineDraftsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDrafts(v []*ListPipelineDraftsResponseBodyDrafts) *ListPipelineDraftsResponseBody
	GetDrafts() []*ListPipelineDraftsResponseBodyDrafts
	SetMaxResults(v int32) *ListPipelineDraftsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListPipelineDraftsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListPipelineDraftsResponseBody
	GetRequestId() *string
}

type ListPipelineDraftsResponseBody struct {
	// The list of draft summaries.
	Drafts []*ListPipelineDraftsResponseBodyDrafts `json:"drafts,omitempty" xml:"drafts,omitempty" type:"Repeated"`
	// The maximum number of results returned in this request.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The reserved token for the next page. The current version always returns an empty string.
	//
	// example:
	//
	// ""
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 9ACFB10A-1B2C-3D4E-5F6G-7H8I9J0K1L2M
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListPipelineDraftsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListPipelineDraftsResponseBody) GoString() string {
	return s.String()
}

func (s *ListPipelineDraftsResponseBody) GetDrafts() []*ListPipelineDraftsResponseBodyDrafts {
	return s.Drafts
}

func (s *ListPipelineDraftsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListPipelineDraftsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListPipelineDraftsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListPipelineDraftsResponseBody) SetDrafts(v []*ListPipelineDraftsResponseBodyDrafts) *ListPipelineDraftsResponseBody {
	s.Drafts = v
	return s
}

func (s *ListPipelineDraftsResponseBody) SetMaxResults(v int32) *ListPipelineDraftsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListPipelineDraftsResponseBody) SetNextToken(v string) *ListPipelineDraftsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListPipelineDraftsResponseBody) SetRequestId(v string) *ListPipelineDraftsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListPipelineDraftsResponseBody) Validate() error {
	if s.Drafts != nil {
		for _, item := range s.Drafts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListPipelineDraftsResponseBodyDrafts struct {
	// The time when the draft was created. The time is in the UTC RFC 3339 format.
	//
	// example:
	//
	// 2026-12-10T02:00:00Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The unique identifier of the draft. For published snapshots, the value is in the published:<pipelineName> format.
	//
	// example:
	//
	// published:my-pipeline
	DraftId *string `json:"draftId,omitempty" xml:"draftId,omitempty"`
	// The draft type. Valid values: DRAFT and PUBLISHED.
	//
	// example:
	//
	// PUBLISHED
	DraftType *string `json:"draftType,omitempty" xml:"draftType,omitempty"`
	// The name of the associated pipeline. An empty string is returned for newly created drafts.
	//
	// example:
	//
	// my-pipeline
	PipelineName *string `json:"pipelineName,omitempty" xml:"pipelineName,omitempty"`
	// The lightweight JSON summary used to display the draft, which includes information such as the source, number of fields, and time.
	//
	// example:
	//
	// {"rowModel":"trace","sourceProject":"demo-project","sourceLogstore":"demo-logstore","modeKey":"create","totalFields":0,"pickerRecordCount":0,"previewNames":"","hasEntryState":false,"createdAt":1796868000000,"updatedAt":1796868300000}
	Summary interface{} `json:"summary,omitempty" xml:"summary,omitempty"`
	// The time when the draft was last saved. The time is in the UTC RFC 3339 format.
	//
	// example:
	//
	// 2026-12-10T02:05:00Z
	UpdateTime *string `json:"updateTime,omitempty" xml:"updateTime,omitempty"`
}

func (s ListPipelineDraftsResponseBodyDrafts) String() string {
	return dara.Prettify(s)
}

func (s ListPipelineDraftsResponseBodyDrafts) GoString() string {
	return s.String()
}

func (s *ListPipelineDraftsResponseBodyDrafts) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListPipelineDraftsResponseBodyDrafts) GetDraftId() *string {
	return s.DraftId
}

func (s *ListPipelineDraftsResponseBodyDrafts) GetDraftType() *string {
	return s.DraftType
}

func (s *ListPipelineDraftsResponseBodyDrafts) GetPipelineName() *string {
	return s.PipelineName
}

func (s *ListPipelineDraftsResponseBodyDrafts) GetSummary() interface{} {
	return s.Summary
}

func (s *ListPipelineDraftsResponseBodyDrafts) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *ListPipelineDraftsResponseBodyDrafts) SetCreateTime(v string) *ListPipelineDraftsResponseBodyDrafts {
	s.CreateTime = &v
	return s
}

func (s *ListPipelineDraftsResponseBodyDrafts) SetDraftId(v string) *ListPipelineDraftsResponseBodyDrafts {
	s.DraftId = &v
	return s
}

func (s *ListPipelineDraftsResponseBodyDrafts) SetDraftType(v string) *ListPipelineDraftsResponseBodyDrafts {
	s.DraftType = &v
	return s
}

func (s *ListPipelineDraftsResponseBodyDrafts) SetPipelineName(v string) *ListPipelineDraftsResponseBodyDrafts {
	s.PipelineName = &v
	return s
}

func (s *ListPipelineDraftsResponseBodyDrafts) SetSummary(v interface{}) *ListPipelineDraftsResponseBodyDrafts {
	s.Summary = v
	return s
}

func (s *ListPipelineDraftsResponseBodyDrafts) SetUpdateTime(v string) *ListPipelineDraftsResponseBodyDrafts {
	s.UpdateTime = &v
	return s
}

func (s *ListPipelineDraftsResponseBodyDrafts) Validate() error {
	return dara.Validate(s)
}
