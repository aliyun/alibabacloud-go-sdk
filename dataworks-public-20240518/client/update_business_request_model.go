// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateBusinessRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessId(v int64) *UpdateBusinessRequest
	GetBusinessId() *int64
	SetBusinessName(v string) *UpdateBusinessRequest
	GetBusinessName() *string
	SetDescription(v string) *UpdateBusinessRequest
	GetDescription() *string
	SetOwner(v string) *UpdateBusinessRequest
	GetOwner() *string
	SetProjectId(v int64) *UpdateBusinessRequest
	GetProjectId() *int64
	SetProjectIdentifier(v string) *UpdateBusinessRequest
	GetProjectIdentifier() *string
}

type UpdateBusinessRequest struct {
	// The ID of the business flow.
	//
	// You can call the [ListBusiness](https://help.aliyun.com/document_detail/173945.html) operation to obtain the ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 300001
	BusinessId *int64 `json:"BusinessId,omitempty" xml:"BusinessId,omitempty"`
	// The name of the business flow.
	//
	// You can call the [ListBusiness](https://help.aliyun.com/document_detail/173945.html) operation to obtain the name.
	//
	// example:
	//
	// firstBusiness
	BusinessName *string `json:"BusinessName,omitempty" xml:"BusinessName,omitempty"`
	// The description of the business flow.
	//
	// example:
	//
	// modified from first business
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The owner of the business flow.
	//
	// You can call the [ListBusiness](https://help.aliyun.com/document_detail/173945.html) operation to obtain the owner.
	//
	// example:
	//
	// 34842****
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The ID of the DataWorks workspace. You can [log on to the DataWorks console](https://dataworks.console.aliyun.com/workspace/list) and go to the workspace configuration page to obtain the workspace ID. You must specify either this parameter or the `ProjectIdentifier` parameter to determine the DataWorks workspace for this API call.
	//
	// example:
	//
	// 10001
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The name of the DataWorks workspace. You can log on to the [DataWorks console](https://dataworks.console.aliyun.com/workspace/list) and go to the workspace configuration page to obtain the workspace name. You must specify either this parameter or the `ProjectId` parameter to determine the DataWorks workspace for this API call.
	//
	// example:
	//
	// project_dw
	ProjectIdentifier *string `json:"ProjectIdentifier,omitempty" xml:"ProjectIdentifier,omitempty"`
}

func (s UpdateBusinessRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateBusinessRequest) GoString() string {
	return s.String()
}

func (s *UpdateBusinessRequest) GetBusinessId() *int64 {
	return s.BusinessId
}

func (s *UpdateBusinessRequest) GetBusinessName() *string {
	return s.BusinessName
}

func (s *UpdateBusinessRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateBusinessRequest) GetOwner() *string {
	return s.Owner
}

func (s *UpdateBusinessRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdateBusinessRequest) GetProjectIdentifier() *string {
	return s.ProjectIdentifier
}

func (s *UpdateBusinessRequest) SetBusinessId(v int64) *UpdateBusinessRequest {
	s.BusinessId = &v
	return s
}

func (s *UpdateBusinessRequest) SetBusinessName(v string) *UpdateBusinessRequest {
	s.BusinessName = &v
	return s
}

func (s *UpdateBusinessRequest) SetDescription(v string) *UpdateBusinessRequest {
	s.Description = &v
	return s
}

func (s *UpdateBusinessRequest) SetOwner(v string) *UpdateBusinessRequest {
	s.Owner = &v
	return s
}

func (s *UpdateBusinessRequest) SetProjectId(v int64) *UpdateBusinessRequest {
	s.ProjectId = &v
	return s
}

func (s *UpdateBusinessRequest) SetProjectIdentifier(v string) *UpdateBusinessRequest {
	s.ProjectIdentifier = &v
	return s
}

func (s *UpdateBusinessRequest) Validate() error {
	return dara.Validate(s)
}
