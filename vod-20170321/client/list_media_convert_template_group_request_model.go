// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMediaConvertTemplateGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListMediaConvertTemplateGroupRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListMediaConvertTemplateGroupRequest
	GetNextToken() *string
}

type ListMediaConvertTemplateGroupRequest struct {
	// The maximum number of entries to return on each page. Default value: **30**. Valid values: **1*	- to **200**.
	//
	// example:
	//
	// 30
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination cursor. You do not need to specify this parameter for the first call. The value is a string in the format of page_N, where N is the page number. You can specify the NextToken value returned in the previous response to obtain the next page. If no NextToken is returned in the response, all data has been read.
	//
	// example:
	//
	// page_2
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
}

func (s ListMediaConvertTemplateGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s ListMediaConvertTemplateGroupRequest) GoString() string {
	return s.String()
}

func (s *ListMediaConvertTemplateGroupRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListMediaConvertTemplateGroupRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListMediaConvertTemplateGroupRequest) SetMaxResults(v int32) *ListMediaConvertTemplateGroupRequest {
	s.MaxResults = &v
	return s
}

func (s *ListMediaConvertTemplateGroupRequest) SetNextToken(v string) *ListMediaConvertTemplateGroupRequest {
	s.NextToken = &v
	return s
}

func (s *ListMediaConvertTemplateGroupRequest) Validate() error {
	return dara.Validate(s)
}
