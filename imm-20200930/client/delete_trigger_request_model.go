// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteTriggerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v string) *DeleteTriggerRequest
	GetId() *string
	SetProjectName(v string) *DeleteTriggerRequest
	GetProjectName() *string
}

type DeleteTriggerRequest struct {
	// The data integration ID. For more information about how to obtain the ID, see [Create a trigger](https://help.aliyun.com/document_detail/479912.html).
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

func (s DeleteTriggerRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteTriggerRequest) GoString() string {
	return s.String()
}

func (s *DeleteTriggerRequest) GetId() *string {
	return s.Id
}

func (s *DeleteTriggerRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *DeleteTriggerRequest) SetId(v string) *DeleteTriggerRequest {
	s.Id = &v
	return s
}

func (s *DeleteTriggerRequest) SetProjectName(v string) *DeleteTriggerRequest {
	s.ProjectName = &v
	return s
}

func (s *DeleteTriggerRequest) Validate() error {
	return dara.Validate(s)
}
