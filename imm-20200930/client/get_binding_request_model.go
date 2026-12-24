// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetBindingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDatasetName(v string) *GetBindingRequest
	GetDatasetName() *string
	SetProjectName(v string) *GetBindingRequest
	GetProjectName() *string
	SetURI(v string) *GetBindingRequest
	GetURI() *string
}

type GetBindingRequest struct {
	// The name of the dataset. For more information about how to obtain the dataset name, see [Create a dataset](https://help.aliyun.com/document_detail/478160.html).
	//
	// example:
	//
	// test-dataset
	DatasetName *string `json:"DatasetName,omitempty" xml:"DatasetName,omitempty"`
	// The name of the project. For more information about how to obtain the project name, see [Create a project](https://help.aliyun.com/document_detail/478153.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// test-project
	ProjectName *string `json:"ProjectName,omitempty" xml:"ProjectName,omitempty"`
	// The URI of the OSS bucket to which the dataset is bound.
	//
	// The URI of an OSS bucket is in the oss://${Bucket} format, where `${Bucket}` is the name of the OSS bucket that resides in the same region as the current project.
	//
	// example:
	//
	// oss://test-bucket
	URI *string `json:"URI,omitempty" xml:"URI,omitempty"`
}

func (s GetBindingRequest) String() string {
	return dara.Prettify(s)
}

func (s GetBindingRequest) GoString() string {
	return s.String()
}

func (s *GetBindingRequest) GetDatasetName() *string {
	return s.DatasetName
}

func (s *GetBindingRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetBindingRequest) GetURI() *string {
	return s.URI
}

func (s *GetBindingRequest) SetDatasetName(v string) *GetBindingRequest {
	s.DatasetName = &v
	return s
}

func (s *GetBindingRequest) SetProjectName(v string) *GetBindingRequest {
	s.ProjectName = &v
	return s
}

func (s *GetBindingRequest) SetURI(v string) *GetBindingRequest {
	s.URI = &v
	return s
}

func (s *GetBindingRequest) Validate() error {
	return dara.Validate(s)
}
