// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPipelineDraftsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDraftType(v string) *ListPipelineDraftsRequest
	GetDraftType() *string
	SetMaxResults(v int32) *ListPipelineDraftsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListPipelineDraftsRequest
	GetNextToken() *string
	SetPipelineName(v string) *ListPipelineDraftsRequest
	GetPipelineName() *string
}

type ListPipelineDraftsRequest struct {
	// The draft type. Valid values: DRAFT (unpublished drafts) and PUBLISHED (published snapshots). Default value: DRAFT.
	//
	// example:
	//
	// DRAFT
	DraftType *string `json:"draftType,omitempty" xml:"draftType,omitempty"`
	// The maximum number of drafts to return in this request. Default value: 20. Maximum value: 50. If you set this parameter to 0, the default value is used. If you set this parameter to a value greater than 50, the maximum value 50 is used.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The reserved pagination parameter. The current version does not support pagination. Omit this parameter.
	//
	// example:
	//
	// ""
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The name of the associated pipeline. If this parameter is not specified or is empty, newly created drafts are queried.
	//
	// example:
	//
	// my-pipeline
	PipelineName *string `json:"pipelineName,omitempty" xml:"pipelineName,omitempty"`
}

func (s ListPipelineDraftsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListPipelineDraftsRequest) GoString() string {
	return s.String()
}

func (s *ListPipelineDraftsRequest) GetDraftType() *string {
	return s.DraftType
}

func (s *ListPipelineDraftsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListPipelineDraftsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListPipelineDraftsRequest) GetPipelineName() *string {
	return s.PipelineName
}

func (s *ListPipelineDraftsRequest) SetDraftType(v string) *ListPipelineDraftsRequest {
	s.DraftType = &v
	return s
}

func (s *ListPipelineDraftsRequest) SetMaxResults(v int32) *ListPipelineDraftsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListPipelineDraftsRequest) SetNextToken(v string) *ListPipelineDraftsRequest {
	s.NextToken = &v
	return s
}

func (s *ListPipelineDraftsRequest) SetPipelineName(v string) *ListPipelineDraftsRequest {
	s.PipelineName = &v
	return s
}

func (s *ListPipelineDraftsRequest) Validate() error {
	return dara.Validate(s)
}
