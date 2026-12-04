// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTenantObjectBindingsByAsyncResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListTenantObjectBindingsByAsyncResponseBodyData) *ListTenantObjectBindingsByAsyncResponseBody
	GetData() *ListTenantObjectBindingsByAsyncResponseBodyData
	SetErrorCode(v string) *ListTenantObjectBindingsByAsyncResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListTenantObjectBindingsByAsyncResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListTenantObjectBindingsByAsyncResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListTenantObjectBindingsByAsyncResponseBody
	GetRequestId() *string
}

type ListTenantObjectBindingsByAsyncResponseBody struct {
	// The binding query results and pagination information.
	Data *ListTenantObjectBindingsByAsyncResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code returned when the call fails.
	//
	// example:
	//
	// InvalidParameter
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the call fails.
	//
	// example:
	//
	// The specified parameter is invalid.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 400
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The request ID, which can be used to locate server-side call logs.
	//
	// example:
	//
	// EFAB5AA9-394A-5B28-81FB-A32F03C4DD13
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListTenantObjectBindingsByAsyncResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListTenantObjectBindingsByAsyncResponseBody) GoString() string {
	return s.String()
}

func (s *ListTenantObjectBindingsByAsyncResponseBody) GetData() *ListTenantObjectBindingsByAsyncResponseBodyData {
	return s.Data
}

func (s *ListTenantObjectBindingsByAsyncResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListTenantObjectBindingsByAsyncResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListTenantObjectBindingsByAsyncResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListTenantObjectBindingsByAsyncResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListTenantObjectBindingsByAsyncResponseBody) SetData(v *ListTenantObjectBindingsByAsyncResponseBodyData) *ListTenantObjectBindingsByAsyncResponseBody {
	s.Data = v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponseBody) SetErrorCode(v string) *ListTenantObjectBindingsByAsyncResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponseBody) SetErrorMsg(v string) *ListTenantObjectBindingsByAsyncResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponseBody) SetHttpCode(v int32) *ListTenantObjectBindingsByAsyncResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponseBody) SetRequestId(v string) *ListTenantObjectBindingsByAsyncResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListTenantObjectBindingsByAsyncResponseBodyData struct {
	// The pagination cursor for the next page. This field is empty when no subsequent records exist.
	//
	// example:
	//
	// next-page-token
	Marker *string `json:"marker,omitempty" xml:"marker,omitempty"`
	// The actual number of bindings returned on the current page.
	//
	// example:
	//
	// 1
	MaxItem *int32 `json:"maxItem,omitempty" xml:"maxItem,omitempty"`
	// The list of bindings on the current page.
	Values []*ListTenantObjectBindingsByAsyncResponseBodyDataValues `json:"values,omitempty" xml:"values,omitempty" type:"Repeated"`
}

func (s ListTenantObjectBindingsByAsyncResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListTenantObjectBindingsByAsyncResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyData) GetMarker() *string {
	return s.Marker
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyData) GetMaxItem() *int32 {
	return s.MaxItem
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyData) GetValues() []*ListTenantObjectBindingsByAsyncResponseBodyDataValues {
	return s.Values
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyData) SetMarker(v string) *ListTenantObjectBindingsByAsyncResponseBodyData {
	s.Marker = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyData) SetMaxItem(v int32) *ListTenantObjectBindingsByAsyncResponseBodyData {
	s.MaxItem = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyData) SetValues(v []*ListTenantObjectBindingsByAsyncResponseBodyDataValues) *ListTenantObjectBindingsByAsyncResponseBodyData {
	s.Values = v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyData) Validate() error {
	if s.Values != nil {
		for _, item := range s.Values {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListTenantObjectBindingsByAsyncResponseBodyDataValues struct {
	// The name of the tenant resource bound to the project.
	//
	// example:
	//
	// example_quota
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The name of the MaxCompute project bound to the resource.
	//
	// example:
	//
	// example_project
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The security configurations of the bound project. This field may be returned when querying projects bound to a resource.
	SecurityProperties *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties `json:"securityProperties,omitempty" xml:"securityProperties,omitempty" type:"Struct"`
	// The current status of the bound project. A value of AVAILABLE indicates that the project is available.
	//
	// example:
	//
	// AVAILABLE
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The type of the returned object. The specific meaning depends on the query dimension. When projects are queried by resource, the project type is returned.
	//
	// example:
	//
	// MANAGED
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListTenantObjectBindingsByAsyncResponseBodyDataValues) String() string {
	return dara.Prettify(s)
}

func (s ListTenantObjectBindingsByAsyncResponseBodyDataValues) GoString() string {
	return s.String()
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValues) GetName() *string {
	return s.Name
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValues) GetProject() *string {
	return s.Project
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValues) GetSecurityProperties() *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties {
	return s.SecurityProperties
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValues) GetStatus() *string {
	return s.Status
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValues) GetType() *string {
	return s.Type
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValues) SetName(v string) *ListTenantObjectBindingsByAsyncResponseBodyDataValues {
	s.Name = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValues) SetProject(v string) *ListTenantObjectBindingsByAsyncResponseBodyDataValues {
	s.Project = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValues) SetSecurityProperties(v *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties) *ListTenantObjectBindingsByAsyncResponseBodyDataValues {
	s.SecurityProperties = v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValues) SetStatus(v string) *ListTenantObjectBindingsByAsyncResponseBodyDataValues {
	s.Status = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValues) SetType(v string) *ListTenantObjectBindingsByAsyncResponseBodyDataValues {
	s.Type = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValues) Validate() error {
	if s.SecurityProperties != nil {
		if err := s.SecurityProperties.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties struct {
	// Indicates whether download permission control is enabled.
	//
	// example:
	//
	// true
	EnableDownloadPrivilege *bool `json:"enableDownloadPrivilege,omitempty" xml:"enableDownloadPrivilege,omitempty"`
	// Indicates whether RAM resource-level access control is enabled.
	//
	// example:
	//
	// true
	EnableRAMResourceAccessControl *bool `json:"enableRAMResourceAccessControl,omitempty" xml:"enableRAMResourceAccessControl,omitempty"`
	// Indicates whether tenant resource access control is enabled.
	//
	// example:
	//
	// true
	EnableTenantResourceAccessControl *bool `json:"enableTenantResourceAccessControl,omitempty" xml:"enableTenantResourceAccessControl,omitempty"`
	// Indicates whether label-based access control is enabled.
	//
	// example:
	//
	// false
	LabelSecurity *bool `json:"labelSecurity,omitempty" xml:"labelSecurity,omitempty"`
	// Indicates whether the object creator has access permissions for the objects they create.
	//
	// example:
	//
	// true
	ObjectCreatorHasAccessPermission *bool `json:"objectCreatorHasAccessPermission,omitempty" xml:"objectCreatorHasAccessPermission,omitempty"`
	// Indicates whether the object creator has grant permissions for the objects they create.
	//
	// example:
	//
	// true
	ObjectCreatorHasGrantPermission *bool `json:"objectCreatorHasGrantPermission,omitempty" xml:"objectCreatorHasGrantPermission,omitempty"`
	// The project protection configurations and exception policies.
	ProjectProtection *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityPropertiesProjectProtection `json:"projectProtection,omitempty" xml:"projectProtection,omitempty" type:"Struct"`
	// Indicates whether ACL authorization is enabled. A value of true indicates that it is enabled, and a value of false indicates that it is disabled.
	//
	// example:
	//
	// true
	UsingAcl *bool `json:"usingAcl,omitempty" xml:"usingAcl,omitempty"`
	// Indicates whether policy authorization is enabled. A value of true indicates that it is enabled, and a value of false indicates that it is disabled.
	//
	// example:
	//
	// true
	UsingPolicy *bool `json:"usingPolicy,omitempty" xml:"usingPolicy,omitempty"`
}

func (s ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties) String() string {
	return dara.Prettify(s)
}

func (s ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties) GoString() string {
	return s.String()
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties) GetEnableDownloadPrivilege() *bool {
	return s.EnableDownloadPrivilege
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties) GetEnableRAMResourceAccessControl() *bool {
	return s.EnableRAMResourceAccessControl
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties) GetEnableTenantResourceAccessControl() *bool {
	return s.EnableTenantResourceAccessControl
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties) GetLabelSecurity() *bool {
	return s.LabelSecurity
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties) GetObjectCreatorHasAccessPermission() *bool {
	return s.ObjectCreatorHasAccessPermission
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties) GetObjectCreatorHasGrantPermission() *bool {
	return s.ObjectCreatorHasGrantPermission
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties) GetProjectProtection() *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityPropertiesProjectProtection {
	return s.ProjectProtection
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties) GetUsingAcl() *bool {
	return s.UsingAcl
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties) GetUsingPolicy() *bool {
	return s.UsingPolicy
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties) SetEnableDownloadPrivilege(v bool) *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties {
	s.EnableDownloadPrivilege = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties) SetEnableRAMResourceAccessControl(v bool) *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties {
	s.EnableRAMResourceAccessControl = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties) SetEnableTenantResourceAccessControl(v bool) *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties {
	s.EnableTenantResourceAccessControl = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties) SetLabelSecurity(v bool) *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties {
	s.LabelSecurity = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties) SetObjectCreatorHasAccessPermission(v bool) *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties {
	s.ObjectCreatorHasAccessPermission = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties) SetObjectCreatorHasGrantPermission(v bool) *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties {
	s.ObjectCreatorHasGrantPermission = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties) SetProjectProtection(v *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityPropertiesProjectProtection) *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties {
	s.ProjectProtection = v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties) SetUsingAcl(v bool) *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties {
	s.UsingAcl = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties) SetUsingPolicy(v bool) *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties {
	s.UsingPolicy = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityProperties) Validate() error {
	if s.ProjectProtection != nil {
		if err := s.ProjectProtection.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityPropertiesProjectProtection struct {
	// The exception policy for project protection, represented as a JSON string.
	//
	// example:
	//
	// {"Version":"1","Statement":[]}
	ExceptionPolicy *string `json:"exceptionPolicy,omitempty" xml:"exceptionPolicy,omitempty"`
	// Indicates whether project protection is enabled.
	//
	// example:
	//
	// true
	Protected *bool `json:"protected,omitempty" xml:"protected,omitempty"`
}

func (s ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityPropertiesProjectProtection) String() string {
	return dara.Prettify(s)
}

func (s ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityPropertiesProjectProtection) GoString() string {
	return s.String()
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityPropertiesProjectProtection) GetExceptionPolicy() *string {
	return s.ExceptionPolicy
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityPropertiesProjectProtection) GetProtected() *bool {
	return s.Protected
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityPropertiesProjectProtection) SetExceptionPolicy(v string) *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityPropertiesProjectProtection {
	s.ExceptionPolicy = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityPropertiesProjectProtection) SetProtected(v bool) *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityPropertiesProjectProtection {
	s.Protected = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponseBodyDataValuesSecurityPropertiesProjectProtection) Validate() error {
	return dara.Validate(s)
}
