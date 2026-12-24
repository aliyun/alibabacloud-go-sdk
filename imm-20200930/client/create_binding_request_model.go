// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateBindingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDatasetName(v string) *CreateBindingRequest
	GetDatasetName() *string
	SetProjectName(v string) *CreateBindingRequest
	GetProjectName() *string
	SetURI(v string) *CreateBindingRequest
	GetURI() *string
}

type CreateBindingRequest struct {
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
	// The URI of the OSS bucket bound to the dataset.
	//
	// The URI of the OSS bucket is in the format of oss://${Bucket}, where `${Bucket}` is the name of the OSS bucket that resides in the same region as the current project.
	//
	// This parameter is required.
	//
	// example:
	//
	// oss://test-bucket
	URI *string `json:"URI,omitempty" xml:"URI,omitempty"`
}

func (s CreateBindingRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateBindingRequest) GoString() string {
	return s.String()
}

func (s *CreateBindingRequest) GetDatasetName() *string {
	return s.DatasetName
}

func (s *CreateBindingRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *CreateBindingRequest) GetURI() *string {
	return s.URI
}

func (s *CreateBindingRequest) SetDatasetName(v string) *CreateBindingRequest {
	s.DatasetName = &v
	return s
}

func (s *CreateBindingRequest) SetProjectName(v string) *CreateBindingRequest {
	s.ProjectName = &v
	return s
}

func (s *CreateBindingRequest) SetURI(v string) *CreateBindingRequest {
	s.URI = &v
	return s
}

func (s *CreateBindingRequest) Validate() error {
	return dara.Validate(s)
}
