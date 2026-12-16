// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateParameterShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *UpdateParameterShrinkRequest
	GetDescription() *string
	SetId(v int64) *UpdateParameterShrinkRequest
	GetId() *int64
	SetOwner(v string) *UpdateParameterShrinkRequest
	GetOwner() *string
	SetPropertiesShrink(v string) *UpdateParameterShrinkRequest
	GetPropertiesShrink() *string
}

type UpdateParameterShrinkRequest struct {
	// The description.
	//
	// example:
	//
	// This is a test parameter
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the parameter to be updated. You can obtain the ID from the `PagingInfo.Parameters[].Id` field in the response of the [ListParameters](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListParameters) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12345
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The account ID of the owner.
	//
	// example:
	//
	// 123456789
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The property configurations of the parameter values to be updated. You can omit this parameter if you only update the owner or description. If you specify `Prod`, the value cannot be empty. If the same environment is specified multiple times, the last item is used.
	PropertiesShrink *string `json:"Properties,omitempty" xml:"Properties,omitempty"`
}

func (s UpdateParameterShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateParameterShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateParameterShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateParameterShrinkRequest) GetId() *int64 {
	return s.Id
}

func (s *UpdateParameterShrinkRequest) GetOwner() *string {
	return s.Owner
}

func (s *UpdateParameterShrinkRequest) GetPropertiesShrink() *string {
	return s.PropertiesShrink
}

func (s *UpdateParameterShrinkRequest) SetDescription(v string) *UpdateParameterShrinkRequest {
	s.Description = &v
	return s
}

func (s *UpdateParameterShrinkRequest) SetId(v int64) *UpdateParameterShrinkRequest {
	s.Id = &v
	return s
}

func (s *UpdateParameterShrinkRequest) SetOwner(v string) *UpdateParameterShrinkRequest {
	s.Owner = &v
	return s
}

func (s *UpdateParameterShrinkRequest) SetPropertiesShrink(v string) *UpdateParameterShrinkRequest {
	s.PropertiesShrink = &v
	return s
}

func (s *UpdateParameterShrinkRequest) Validate() error {
	return dara.Validate(s)
}
