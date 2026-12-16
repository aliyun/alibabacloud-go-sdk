// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRenameWorkflowDefinitionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v string) *RenameWorkflowDefinitionRequest
	GetId() *string
	SetName(v string) *RenameWorkflowDefinitionRequest
	GetName() *string
	SetProjectId(v int64) *RenameWorkflowDefinitionRequest
	GetProjectId() *int64
}

type RenameWorkflowDefinitionRequest struct {
	// The unique identifier of the data development workflow.
	//
	// 	Notice: This field was of the Long type before SDK version 8.0.0, and is of the String type in SDK version 8.0.0 and later. **This change does not affect the normal use of the SDK, and the parameter is still returned based on the type defined in the SDK**. The type change may cause project compilation failures only when you upgrade the SDK across version 8.0.0. In this case, you must manually correct the data type.
	//
	// This parameter is required.
	//
	// example:
	//
	// 463497880880954****
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The new name.
	//
	// This parameter is required.
	//
	// example:
	//
	// Rename
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the DataWorks workspace. You can log on to the [DataWorks console](https://workbench.data.aliyun.com/console) and go to the Workspace Configuration page to obtain the workspace ID. This parameter specifies the DataWorks workspace for this API operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10000
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s RenameWorkflowDefinitionRequest) String() string {
	return dara.Prettify(s)
}

func (s RenameWorkflowDefinitionRequest) GoString() string {
	return s.String()
}

func (s *RenameWorkflowDefinitionRequest) GetId() *string {
	return s.Id
}

func (s *RenameWorkflowDefinitionRequest) GetName() *string {
	return s.Name
}

func (s *RenameWorkflowDefinitionRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *RenameWorkflowDefinitionRequest) SetId(v string) *RenameWorkflowDefinitionRequest {
	s.Id = &v
	return s
}

func (s *RenameWorkflowDefinitionRequest) SetName(v string) *RenameWorkflowDefinitionRequest {
	s.Name = &v
	return s
}

func (s *RenameWorkflowDefinitionRequest) SetProjectId(v int64) *RenameWorkflowDefinitionRequest {
	s.ProjectId = &v
	return s
}

func (s *RenameWorkflowDefinitionRequest) Validate() error {
	return dara.Validate(s)
}
