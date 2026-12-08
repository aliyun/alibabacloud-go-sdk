// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentSkillsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListAgentSkillsResponseBodyData) *ListAgentSkillsResponseBody
	GetData() *ListAgentSkillsResponseBodyData
	SetRequestId(v string) *ListAgentSkillsResponseBody
	GetRequestId() *string
}

type ListAgentSkillsResponseBody struct {
	// The response data.
	Data *ListAgentSkillsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 700683DE-***-7DF9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListAgentSkillsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAgentSkillsResponseBody) GoString() string {
	return s.String()
}

func (s *ListAgentSkillsResponseBody) GetData() *ListAgentSkillsResponseBodyData {
	return s.Data
}

func (s *ListAgentSkillsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAgentSkillsResponseBody) SetData(v *ListAgentSkillsResponseBodyData) *ListAgentSkillsResponseBody {
	s.Data = v
	return s
}

func (s *ListAgentSkillsResponseBody) SetRequestId(v string) *ListAgentSkillsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAgentSkillsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAgentSkillsResponseBodyData struct {
	// The list of skills.
	Content []*ListAgentSkillsResponseBodyDataContent `json:"Content,omitempty" xml:"Content,omitempty" type:"Repeated"`
	// The page size.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token. An empty value indicates that no more data is available.
	//
	// example:
	//
	// MTA=
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The total number of skills.
	//
	// example:
	//
	// 4
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListAgentSkillsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListAgentSkillsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListAgentSkillsResponseBodyData) GetContent() []*ListAgentSkillsResponseBodyDataContent {
	return s.Content
}

func (s *ListAgentSkillsResponseBodyData) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAgentSkillsResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAgentSkillsResponseBodyData) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListAgentSkillsResponseBodyData) SetContent(v []*ListAgentSkillsResponseBodyDataContent) *ListAgentSkillsResponseBodyData {
	s.Content = v
	return s
}

func (s *ListAgentSkillsResponseBodyData) SetMaxResults(v int32) *ListAgentSkillsResponseBodyData {
	s.MaxResults = &v
	return s
}

func (s *ListAgentSkillsResponseBodyData) SetNextToken(v string) *ListAgentSkillsResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *ListAgentSkillsResponseBodyData) SetTotalCount(v int32) *ListAgentSkillsResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListAgentSkillsResponseBodyData) Validate() error {
	if s.Content != nil {
		for _, item := range s.Content {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAgentSkillsResponseBodyDataContent struct {
	// The skill name.
	//
	// example:
	//
	// alibabacloud-cloudbackup-skill
	SkillName *string `json:"SkillName,omitempty" xml:"SkillName,omitempty"`
	// The skill scope.
	//
	// example:
	//
	// system
	SkillScope *string `json:"SkillScope,omitempty" xml:"SkillScope,omitempty"`
}

func (s ListAgentSkillsResponseBodyDataContent) String() string {
	return dara.Prettify(s)
}

func (s ListAgentSkillsResponseBodyDataContent) GoString() string {
	return s.String()
}

func (s *ListAgentSkillsResponseBodyDataContent) GetSkillName() *string {
	return s.SkillName
}

func (s *ListAgentSkillsResponseBodyDataContent) GetSkillScope() *string {
	return s.SkillScope
}

func (s *ListAgentSkillsResponseBodyDataContent) SetSkillName(v string) *ListAgentSkillsResponseBodyDataContent {
	s.SkillName = &v
	return s
}

func (s *ListAgentSkillsResponseBodyDataContent) SetSkillScope(v string) *ListAgentSkillsResponseBodyDataContent {
	s.SkillScope = &v
	return s
}

func (s *ListAgentSkillsResponseBodyDataContent) Validate() error {
	return dara.Validate(s)
}
