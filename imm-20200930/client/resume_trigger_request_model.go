// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iResumeTriggerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v string) *ResumeTriggerRequest
	GetId() *string
	SetProjectName(v string) *ResumeTriggerRequest
	GetProjectName() *string
}

type ResumeTriggerRequest struct {
	// The data ingestion ID. For more information about how to obtain the ID, see [Create a trigger](https://help.aliyun.com/document_detail/479912.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// trigger-9f72636a-0f0c-4baf-ae78-38b27b******
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The name of the project. For more information about how to obtain the project name, see [Create a project](https://help.aliyun.com/document_detail/478153.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// test-project
	ProjectName *string `json:"ProjectName,omitempty" xml:"ProjectName,omitempty"`
}

func (s ResumeTriggerRequest) String() string {
	return dara.Prettify(s)
}

func (s ResumeTriggerRequest) GoString() string {
	return s.String()
}

func (s *ResumeTriggerRequest) GetId() *string {
	return s.Id
}

func (s *ResumeTriggerRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *ResumeTriggerRequest) SetId(v string) *ResumeTriggerRequest {
	s.Id = &v
	return s
}

func (s *ResumeTriggerRequest) SetProjectName(v string) *ResumeTriggerRequest {
	s.ProjectName = &v
	return s
}

func (s *ResumeTriggerRequest) Validate() error {
	return dara.Validate(s)
}
