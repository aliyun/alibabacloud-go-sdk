// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDatasetsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDatasetName(v string) *ListDatasetsShrinkRequest
	GetDatasetName() *string
	SetLabelsShrink(v string) *ListDatasetsShrinkRequest
	GetLabelsShrink() *string
	SetMaxResults(v int32) *ListDatasetsShrinkRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListDatasetsShrinkRequest
	GetNextToken() *string
}

type ListDatasetsShrinkRequest struct {
	// Filters datasets by a substring of the dataset name. If omitted, no name filtering is applied. Wildcards are treated as literal characters.
	//
	// example:
	//
	// product_faq_dataset
	DatasetName *string `json:"datasetName,omitempty" xml:"datasetName,omitempty"`
	// Filters datasets by labels.
	//
	// example:
	//
	// {
	//
	// 	"Agent": ["Member Marketing"]
	//
	// }
	LabelsShrink *string `json:"labels,omitempty" xml:"labels,omitempty"`
	// The maximum number of entries to return per page. Valid values: 1 to 100. Default value: 100.
	//
	// example:
	//
	// 100
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token. You do not need to specify this parameter in the first request. For subsequent requests, pass the nextToken returned in the previous response.
	//
	// example:
	//
	// RsfoUqpOJd5nd0F1e4OquY/7dKNGp1JMgsKtvCagmtY=
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListDatasetsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListDatasetsShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListDatasetsShrinkRequest) GetDatasetName() *string {
	return s.DatasetName
}

func (s *ListDatasetsShrinkRequest) GetLabelsShrink() *string {
	return s.LabelsShrink
}

func (s *ListDatasetsShrinkRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListDatasetsShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListDatasetsShrinkRequest) SetDatasetName(v string) *ListDatasetsShrinkRequest {
	s.DatasetName = &v
	return s
}

func (s *ListDatasetsShrinkRequest) SetLabelsShrink(v string) *ListDatasetsShrinkRequest {
	s.LabelsShrink = &v
	return s
}

func (s *ListDatasetsShrinkRequest) SetMaxResults(v int32) *ListDatasetsShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *ListDatasetsShrinkRequest) SetNextToken(v string) *ListDatasetsShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *ListDatasetsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
