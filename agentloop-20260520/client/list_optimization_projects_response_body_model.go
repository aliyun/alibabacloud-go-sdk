// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListOptimizationProjectsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListOptimizationProjectsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListOptimizationProjectsResponseBody
	GetNextToken() *string
	SetProjects(v []*OptimizationProjectSummary) *ListOptimizationProjectsResponseBody
	GetProjects() []*OptimizationProjectSummary
	SetRequestId(v string) *ListOptimizationProjectsResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListOptimizationProjectsResponseBody
	GetTotalCount() *int32
}

type ListOptimizationProjectsResponseBody struct {
	// The maximum number of items per page for the current query.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// An empty string indicates that the last page has been reached.
	//
	// example:
	//
	// eyJ2IjoxLCJsayI6ImRpbmd0YWxrLXFhIn0.9-SlYAIYfBTWhYruMsV3m1UPW0JDDb1GDtwT5aTT0Wg
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The list of optimization projects.
	//
	// example:
	//
	// [{"projectName":"dingtalk-qa","status":"Active"}]
	Projects []*OptimizationProjectSummary `json:"projects,omitempty" xml:"projects,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// 9ACFB10A-1B2C-3D4E-5F6A-7B8C9D0E1F2A
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of optimization projects in the Active state within the space.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListOptimizationProjectsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListOptimizationProjectsResponseBody) GoString() string {
	return s.String()
}

func (s *ListOptimizationProjectsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListOptimizationProjectsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListOptimizationProjectsResponseBody) GetProjects() []*OptimizationProjectSummary {
	return s.Projects
}

func (s *ListOptimizationProjectsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListOptimizationProjectsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListOptimizationProjectsResponseBody) SetMaxResults(v int32) *ListOptimizationProjectsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListOptimizationProjectsResponseBody) SetNextToken(v string) *ListOptimizationProjectsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListOptimizationProjectsResponseBody) SetProjects(v []*OptimizationProjectSummary) *ListOptimizationProjectsResponseBody {
	s.Projects = v
	return s
}

func (s *ListOptimizationProjectsResponseBody) SetRequestId(v string) *ListOptimizationProjectsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListOptimizationProjectsResponseBody) SetTotalCount(v int32) *ListOptimizationProjectsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListOptimizationProjectsResponseBody) Validate() error {
	if s.Projects != nil {
		for _, item := range s.Projects {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
