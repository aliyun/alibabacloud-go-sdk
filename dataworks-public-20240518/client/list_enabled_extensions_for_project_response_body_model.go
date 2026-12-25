// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEnabledExtensionsForProjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetExtensions(v []*ListEnabledExtensionsForProjectResponseBodyExtensions) *ListEnabledExtensionsForProjectResponseBody
	GetExtensions() []*ListEnabledExtensionsForProjectResponseBodyExtensions
	SetRequestId(v string) *ListEnabledExtensionsForProjectResponseBody
	GetRequestId() *string
}

type ListEnabledExtensionsForProjectResponseBody struct {
	// The list of extensions that take effect under the specified conditions. An empty array is returned if no matches are found.
	Extensions []*ListEnabledExtensionsForProjectResponseBodyExtensions `json:"Extensions,omitempty" xml:"Extensions,omitempty" type:"Repeated"`
	// The unique identifier of the request. Provide this value when troubleshooting issues.
	//
	// example:
	//
	// 4BFA702A-9F6B-4ACF-81B5-0E6EF10EE825
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListEnabledExtensionsForProjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListEnabledExtensionsForProjectResponseBody) GoString() string {
	return s.String()
}

func (s *ListEnabledExtensionsForProjectResponseBody) GetExtensions() []*ListEnabledExtensionsForProjectResponseBodyExtensions {
	return s.Extensions
}

func (s *ListEnabledExtensionsForProjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListEnabledExtensionsForProjectResponseBody) SetExtensions(v []*ListEnabledExtensionsForProjectResponseBodyExtensions) *ListEnabledExtensionsForProjectResponseBody {
	s.Extensions = v
	return s
}

func (s *ListEnabledExtensionsForProjectResponseBody) SetRequestId(v string) *ListEnabledExtensionsForProjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListEnabledExtensionsForProjectResponseBody) Validate() error {
	if s.Extensions != nil {
		for _, item := range s.Extensions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListEnabledExtensionsForProjectResponseBodyExtensions struct {
	// The ID of the user who created the extension.
	//
	// example:
	//
	// 21323672****5500
	CreateUser *string `json:"CreateUser,omitempty" xml:"CreateUser,omitempty"`
	// The unique code of the extension. You can use this value to verify the query results after enabling or disabling the extension.
	//
	// example:
	//
	// a12bc3456789426e9f013ab456789def
	ExtensionCode *string `json:"ExtensionCode,omitempty" xml:"ExtensionCode,omitempty"`
	// The description of the extension.
	//
	// example:
	//
	// Checks whether the code complies with team specifications before submitting an SQL file
	ExtensionDesc *string `json:"ExtensionDesc,omitempty" xml:"ExtensionDesc,omitempty"`
	// The name of the extension.
	//
	// example:
	//
	// SQL submission specification check
	ExtensionName *string `json:"ExtensionName,omitempty" xml:"ExtensionName,omitempty"`
	// The ID of the user who last modified the extension. This field may not be returned if the modifier information is not provided.
	//
	// example:
	//
	// 21323672****5501
	ModifyUser *string `json:"ModifyUser,omitempty" xml:"ModifyUser,omitempty"`
	// The user ID of the extension owner.
	//
	// example:
	//
	// 21323672****5500
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The parameter settings of the extension. This field may be absent when querying extensions that apply to an event. To view the settings, call the GetExtension operation.
	//
	// example:
	//
	// extension.project.disabled=123458
	ParameterSetting *string `json:"ParameterSetting,omitempty" xml:"ParameterSetting,omitempty"`
	// The ID of the tenant to which the extension belongs.
	//
	// example:
	//
	// 123456789012345
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
}

func (s ListEnabledExtensionsForProjectResponseBodyExtensions) String() string {
	return dara.Prettify(s)
}

func (s ListEnabledExtensionsForProjectResponseBodyExtensions) GoString() string {
	return s.String()
}

func (s *ListEnabledExtensionsForProjectResponseBodyExtensions) GetCreateUser() *string {
	return s.CreateUser
}

func (s *ListEnabledExtensionsForProjectResponseBodyExtensions) GetExtensionCode() *string {
	return s.ExtensionCode
}

func (s *ListEnabledExtensionsForProjectResponseBodyExtensions) GetExtensionDesc() *string {
	return s.ExtensionDesc
}

func (s *ListEnabledExtensionsForProjectResponseBodyExtensions) GetExtensionName() *string {
	return s.ExtensionName
}

func (s *ListEnabledExtensionsForProjectResponseBodyExtensions) GetModifyUser() *string {
	return s.ModifyUser
}

func (s *ListEnabledExtensionsForProjectResponseBodyExtensions) GetOwner() *string {
	return s.Owner
}

func (s *ListEnabledExtensionsForProjectResponseBodyExtensions) GetParameterSetting() *string {
	return s.ParameterSetting
}

func (s *ListEnabledExtensionsForProjectResponseBodyExtensions) GetTenantId() *int64 {
	return s.TenantId
}

func (s *ListEnabledExtensionsForProjectResponseBodyExtensions) SetCreateUser(v string) *ListEnabledExtensionsForProjectResponseBodyExtensions {
	s.CreateUser = &v
	return s
}

func (s *ListEnabledExtensionsForProjectResponseBodyExtensions) SetExtensionCode(v string) *ListEnabledExtensionsForProjectResponseBodyExtensions {
	s.ExtensionCode = &v
	return s
}

func (s *ListEnabledExtensionsForProjectResponseBodyExtensions) SetExtensionDesc(v string) *ListEnabledExtensionsForProjectResponseBodyExtensions {
	s.ExtensionDesc = &v
	return s
}

func (s *ListEnabledExtensionsForProjectResponseBodyExtensions) SetExtensionName(v string) *ListEnabledExtensionsForProjectResponseBodyExtensions {
	s.ExtensionName = &v
	return s
}

func (s *ListEnabledExtensionsForProjectResponseBodyExtensions) SetModifyUser(v string) *ListEnabledExtensionsForProjectResponseBodyExtensions {
	s.ModifyUser = &v
	return s
}

func (s *ListEnabledExtensionsForProjectResponseBodyExtensions) SetOwner(v string) *ListEnabledExtensionsForProjectResponseBodyExtensions {
	s.Owner = &v
	return s
}

func (s *ListEnabledExtensionsForProjectResponseBodyExtensions) SetParameterSetting(v string) *ListEnabledExtensionsForProjectResponseBodyExtensions {
	s.ParameterSetting = &v
	return s
}

func (s *ListEnabledExtensionsForProjectResponseBodyExtensions) SetTenantId(v int64) *ListEnabledExtensionsForProjectResponseBodyExtensions {
	s.TenantId = &v
	return s
}

func (s *ListEnabledExtensionsForProjectResponseBodyExtensions) Validate() error {
	return dara.Validate(s)
}
