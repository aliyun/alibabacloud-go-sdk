// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDataQualityTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v string) *UpdateDataQualityTemplateRequest
	GetId() *string
	SetOwner(v string) *UpdateDataQualityTemplateRequest
	GetOwner() *string
	SetProjectId(v int64) *UpdateDataQualityTemplateRequest
	GetProjectId() *int64
	SetSpec(v string) *UpdateDataQualityTemplateRequest
	GetSpec() *string
}

type UpdateDataQualityTemplateRequest struct {
	// The ID of the custom rule template. You can obtain the ID from the `PageInfo.DataQualityTemplates[].Id` parameter in the response of the [ListDataQualityTemplates](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListDataQualityTemplates) operation.
	//
	// example:
	//
	// USER_DEFINED:2001
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The account ID of the owner.
	//
	// example:
	//
	// 95279527****
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The project ID.
	//
	// example:
	//
	// 100001
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The rule template configuration, passed as a string in YAML format. For more information about the configuration items, see [Data quality spec configuration](https://help.aliyun.com/document_detail/2963394.html).
	//
	// example:
	//
	// name: Order table row count check
	//
	// catalog: Data quality/Completeness
	//
	// assertion: "row_count > 0"
	Spec *string `json:"Spec,omitempty" xml:"Spec,omitempty"`
}

func (s UpdateDataQualityTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataQualityTemplateRequest) GoString() string {
	return s.String()
}

func (s *UpdateDataQualityTemplateRequest) GetId() *string {
	return s.Id
}

func (s *UpdateDataQualityTemplateRequest) GetOwner() *string {
	return s.Owner
}

func (s *UpdateDataQualityTemplateRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdateDataQualityTemplateRequest) GetSpec() *string {
	return s.Spec
}

func (s *UpdateDataQualityTemplateRequest) SetId(v string) *UpdateDataQualityTemplateRequest {
	s.Id = &v
	return s
}

func (s *UpdateDataQualityTemplateRequest) SetOwner(v string) *UpdateDataQualityTemplateRequest {
	s.Owner = &v
	return s
}

func (s *UpdateDataQualityTemplateRequest) SetProjectId(v int64) *UpdateDataQualityTemplateRequest {
	s.ProjectId = &v
	return s
}

func (s *UpdateDataQualityTemplateRequest) SetSpec(v string) *UpdateDataQualityTemplateRequest {
	s.Spec = &v
	return s
}

func (s *UpdateDataQualityTemplateRequest) Validate() error {
	return dara.Validate(s)
}
