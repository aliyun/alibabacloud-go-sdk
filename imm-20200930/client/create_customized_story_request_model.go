// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCustomizedStoryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCover(v *CreateCustomizedStoryRequestCover) *CreateCustomizedStoryRequest
	GetCover() *CreateCustomizedStoryRequestCover
	SetCustomLabels(v map[string]interface{}) *CreateCustomizedStoryRequest
	GetCustomLabels() map[string]interface{}
	SetDatasetName(v string) *CreateCustomizedStoryRequest
	GetDatasetName() *string
	SetFiles(v []*CreateCustomizedStoryRequestFiles) *CreateCustomizedStoryRequest
	GetFiles() []*CreateCustomizedStoryRequestFiles
	SetProjectName(v string) *CreateCustomizedStoryRequest
	GetProjectName() *string
	SetStoryName(v string) *CreateCustomizedStoryRequest
	GetStoryName() *string
	SetStorySubType(v string) *CreateCustomizedStoryRequest
	GetStorySubType() *string
	SetStoryType(v string) *CreateCustomizedStoryRequest
	GetStoryType() *string
}

type CreateCustomizedStoryRequest struct {
	// The cover of the story. You can specify an image as the cover for the custom story.
	//
	// This parameter is required.
	Cover *CreateCustomizedStoryRequestCover `json:"Cover,omitempty" xml:"Cover,omitempty" type:"Struct"`
	// The custom labels. These labels mark user-defined information for the story and can be used for retrieval.
	//
	// example:
	//
	// {
	//
	//       "MyStoryLabel": "HolidayStory"
	//
	// }
	CustomLabels map[string]interface{} `json:"CustomLabels,omitempty" xml:"CustomLabels,omitempty"`
	// The name of the dataset. For more information about how to obtain the name, see [Create a dataset](https://help.aliyun.com/document_detail/478160.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// dataset001
	DatasetName *string `json:"DatasetName,omitempty" xml:"DatasetName,omitempty"`
	// The list of files for the custom story. Each custom story supports up to 100 files.
	//
	// This parameter is required.
	Files []*CreateCustomizedStoryRequestFiles `json:"Files,omitempty" xml:"Files,omitempty" type:"Repeated"`
	// The name of the project. For more information about how to obtain the name, see [Create a project](https://help.aliyun.com/document_detail/478153.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// immtest
	ProjectName *string `json:"ProjectName,omitempty" xml:"ProjectName,omitempty"`
	// The name of the story.
	//
	// This parameter is required.
	//
	// example:
	//
	// name1
	StoryName *string `json:"StoryName,omitempty" xml:"StoryName,omitempty"`
	// The subtype of the story. Specifies the subtype of the album story to generate. For type descriptions and valid values, see [Story types and subtypes](https://help.aliyun.com/document_detail/2743998.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// Solo
	StorySubType *string `json:"StorySubType,omitempty" xml:"StorySubType,omitempty"`
	// The type of the story. Specifies the type of the album story to generate. For type descriptions and valid values, see [Story types and subtypes](https://help.aliyun.com/document_detail/2743998.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// PeopleMemory
	StoryType *string `json:"StoryType,omitempty" xml:"StoryType,omitempty"`
}

func (s CreateCustomizedStoryRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomizedStoryRequest) GoString() string {
	return s.String()
}

func (s *CreateCustomizedStoryRequest) GetCover() *CreateCustomizedStoryRequestCover {
	return s.Cover
}

func (s *CreateCustomizedStoryRequest) GetCustomLabels() map[string]interface{} {
	return s.CustomLabels
}

func (s *CreateCustomizedStoryRequest) GetDatasetName() *string {
	return s.DatasetName
}

func (s *CreateCustomizedStoryRequest) GetFiles() []*CreateCustomizedStoryRequestFiles {
	return s.Files
}

func (s *CreateCustomizedStoryRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *CreateCustomizedStoryRequest) GetStoryName() *string {
	return s.StoryName
}

func (s *CreateCustomizedStoryRequest) GetStorySubType() *string {
	return s.StorySubType
}

func (s *CreateCustomizedStoryRequest) GetStoryType() *string {
	return s.StoryType
}

func (s *CreateCustomizedStoryRequest) SetCover(v *CreateCustomizedStoryRequestCover) *CreateCustomizedStoryRequest {
	s.Cover = v
	return s
}

func (s *CreateCustomizedStoryRequest) SetCustomLabels(v map[string]interface{}) *CreateCustomizedStoryRequest {
	s.CustomLabels = v
	return s
}

func (s *CreateCustomizedStoryRequest) SetDatasetName(v string) *CreateCustomizedStoryRequest {
	s.DatasetName = &v
	return s
}

func (s *CreateCustomizedStoryRequest) SetFiles(v []*CreateCustomizedStoryRequestFiles) *CreateCustomizedStoryRequest {
	s.Files = v
	return s
}

func (s *CreateCustomizedStoryRequest) SetProjectName(v string) *CreateCustomizedStoryRequest {
	s.ProjectName = &v
	return s
}

func (s *CreateCustomizedStoryRequest) SetStoryName(v string) *CreateCustomizedStoryRequest {
	s.StoryName = &v
	return s
}

func (s *CreateCustomizedStoryRequest) SetStorySubType(v string) *CreateCustomizedStoryRequest {
	s.StorySubType = &v
	return s
}

func (s *CreateCustomizedStoryRequest) SetStoryType(v string) *CreateCustomizedStoryRequest {
	s.StoryType = &v
	return s
}

func (s *CreateCustomizedStoryRequest) Validate() error {
	if s.Cover != nil {
		if err := s.Cover.Validate(); err != nil {
			return err
		}
	}
	if s.Files != nil {
		for _, item := range s.Files {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateCustomizedStoryRequestCover struct {
	// The URI of the cover image for the story.
	//
	// This parameter is required.
	//
	// example:
	//
	// oss://test-bucket/test-object.jpg
	URI *string `json:"URI,omitempty" xml:"URI,omitempty"`
}

func (s CreateCustomizedStoryRequestCover) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomizedStoryRequestCover) GoString() string {
	return s.String()
}

func (s *CreateCustomizedStoryRequestCover) GetURI() *string {
	return s.URI
}

func (s *CreateCustomizedStoryRequestCover) SetURI(v string) *CreateCustomizedStoryRequestCover {
	s.URI = &v
	return s
}

func (s *CreateCustomizedStoryRequestCover) Validate() error {
	return dara.Validate(s)
}

type CreateCustomizedStoryRequestFiles struct {
	// The URI of a file in the story.
	//
	// This parameter is required.
	//
	// example:
	//
	// [
	//
	//       {
	//
	//             "URI": "oss://test-bucket/test-object_1.jpg"
	//
	//       },
	//
	// {
	//
	//             "URI": "oss://test-bucket/test-object_2.jpg"
	//
	//       }
	//
	// ]
	URI *string `json:"URI,omitempty" xml:"URI,omitempty"`
}

func (s CreateCustomizedStoryRequestFiles) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomizedStoryRequestFiles) GoString() string {
	return s.String()
}

func (s *CreateCustomizedStoryRequestFiles) GetURI() *string {
	return s.URI
}

func (s *CreateCustomizedStoryRequestFiles) SetURI(v string) *CreateCustomizedStoryRequestFiles {
	s.URI = &v
	return s
}

func (s *CreateCustomizedStoryRequestFiles) Validate() error {
	return dara.Validate(s)
}
