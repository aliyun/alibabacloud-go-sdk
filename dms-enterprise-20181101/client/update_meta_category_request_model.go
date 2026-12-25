// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateMetaCategoryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCategoryId(v int64) *UpdateMetaCategoryRequest
	GetCategoryId() *int64
	SetDescription(v string) *UpdateMetaCategoryRequest
	GetDescription() *string
	SetName(v string) *UpdateMetaCategoryRequest
	GetName() *string
	SetOwnerIds(v []*int64) *UpdateMetaCategoryRequest
	GetOwnerIds() []*int64
	SetRemark(v string) *UpdateMetaCategoryRequest
	GetRemark() *string
	SetTid(v int64) *UpdateMetaCategoryRequest
	GetTid() *int64
}

type UpdateMetaCategoryRequest struct {
	// The category ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30000181325
	CategoryId *int64 `json:"CategoryId,omitempty" xml:"CategoryId,omitempty"`
	// The description.
	//
	// example:
	//
	// test
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The updated category name.
	//
	// example:
	//
	// Test template
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The user IDs of the owners. Separate multiple user IDs with commas (,). You can call the [GetUser](https://help.aliyun.com/document_detail/147098.html) or [ListUsers](https://help.aliyun.com/document_detail/141938.html) operation to obtain the value of UserId.
	//
	// >The parameter name for the user ID is UserId.
	OwnerIds []*int64 `json:"OwnerIds,omitempty" xml:"OwnerIds,omitempty" type:"Repeated"`
	// The remark.
	//
	// example:
	//
	// ouyanglong
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The tenant ID. You can call the [GetUserActiveTenant](https://help.aliyun.com/document_detail/198073.html) or [ListUserTenants](https://help.aliyun.com/document_detail/198074.html) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 23****
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
}

func (s UpdateMetaCategoryRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateMetaCategoryRequest) GoString() string {
	return s.String()
}

func (s *UpdateMetaCategoryRequest) GetCategoryId() *int64 {
	return s.CategoryId
}

func (s *UpdateMetaCategoryRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateMetaCategoryRequest) GetName() *string {
	return s.Name
}

func (s *UpdateMetaCategoryRequest) GetOwnerIds() []*int64 {
	return s.OwnerIds
}

func (s *UpdateMetaCategoryRequest) GetRemark() *string {
	return s.Remark
}

func (s *UpdateMetaCategoryRequest) GetTid() *int64 {
	return s.Tid
}

func (s *UpdateMetaCategoryRequest) SetCategoryId(v int64) *UpdateMetaCategoryRequest {
	s.CategoryId = &v
	return s
}

func (s *UpdateMetaCategoryRequest) SetDescription(v string) *UpdateMetaCategoryRequest {
	s.Description = &v
	return s
}

func (s *UpdateMetaCategoryRequest) SetName(v string) *UpdateMetaCategoryRequest {
	s.Name = &v
	return s
}

func (s *UpdateMetaCategoryRequest) SetOwnerIds(v []*int64) *UpdateMetaCategoryRequest {
	s.OwnerIds = v
	return s
}

func (s *UpdateMetaCategoryRequest) SetRemark(v string) *UpdateMetaCategoryRequest {
	s.Remark = &v
	return s
}

func (s *UpdateMetaCategoryRequest) SetTid(v int64) *UpdateMetaCategoryRequest {
	s.Tid = &v
	return s
}

func (s *UpdateMetaCategoryRequest) Validate() error {
	return dara.Validate(s)
}
