// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListBindingsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDatasetName(v string) *ListBindingsRequest
	GetDatasetName() *string
	SetMaxResults(v int64) *ListBindingsRequest
	GetMaxResults() *int64
	SetName(v string) *ListBindingsRequest
	GetName() *string
	SetNextToken(v string) *ListBindingsRequest
	GetNextToken() *string
	SetProjectName(v string) *ListBindingsRequest
	GetProjectName() *string
	SetURI(v string) *ListBindingsRequest
	GetURI() *string
}

type ListBindingsRequest struct {
	// The name of the dataset. For more information about how to obtain the dataset name, see [Create a dataset](https://help.aliyun.com/document_detail/478160.html).
	//
	// example:
	//
	// test-dataset
	DatasetName *string `json:"DatasetName,omitempty" xml:"DatasetName,omitempty"`
	// - The maximum number of bindings to return. Valid values: 0 to 200.
	//
	// - If you do not specify this parameter or set it to 0, the default value is 100.
	//
	// example:
	//
	// 20
	MaxResults *int64 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The name of the binding task.
	//
	// example:
	//
	// imm
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// - The token used to return the next page when the total number of bindings exceeds the value of MaxResults.
	//
	// - The list of bindings is returned in lexicographical order starting from the NextToken value.
	//
	// - Leave this parameter empty when you call this operation for the first time.
	//
	// example:
	//
	// immtest:dataset001:examplebucket01
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The name of the project. For more information about how to obtain the project name, see [Create a project](https://help.aliyun.com/document_detail/478153.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// test-project
	ProjectName *string `json:"ProjectName,omitempty" xml:"ProjectName,omitempty"`
	// The URI of the source OSS bucket.
	//
	// example:
	//
	// oss://example-bucket
	URI *string `json:"URI,omitempty" xml:"URI,omitempty"`
}

func (s ListBindingsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListBindingsRequest) GoString() string {
	return s.String()
}

func (s *ListBindingsRequest) GetDatasetName() *string {
	return s.DatasetName
}

func (s *ListBindingsRequest) GetMaxResults() *int64 {
	return s.MaxResults
}

func (s *ListBindingsRequest) GetName() *string {
	return s.Name
}

func (s *ListBindingsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListBindingsRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *ListBindingsRequest) GetURI() *string {
	return s.URI
}

func (s *ListBindingsRequest) SetDatasetName(v string) *ListBindingsRequest {
	s.DatasetName = &v
	return s
}

func (s *ListBindingsRequest) SetMaxResults(v int64) *ListBindingsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListBindingsRequest) SetName(v string) *ListBindingsRequest {
	s.Name = &v
	return s
}

func (s *ListBindingsRequest) SetNextToken(v string) *ListBindingsRequest {
	s.NextToken = &v
	return s
}

func (s *ListBindingsRequest) SetProjectName(v string) *ListBindingsRequest {
	s.ProjectName = &v
	return s
}

func (s *ListBindingsRequest) SetURI(v string) *ListBindingsRequest {
	s.URI = &v
	return s
}

func (s *ListBindingsRequest) Validate() error {
	return dara.Validate(s)
}
