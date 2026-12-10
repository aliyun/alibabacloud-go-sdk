// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAllTenantRolesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListAllTenantRolesResponseBodyData) *ListAllTenantRolesResponseBody
	GetData() *ListAllTenantRolesResponseBodyData
	SetRequestId(v string) *ListAllTenantRolesResponseBody
	GetRequestId() *string
}

type ListAllTenantRolesResponseBody struct {
	// The list of tenant roles.
	Data *ListAllTenantRolesResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The unique ID of the API request. You can provide this ID to troubleshoot API call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListAllTenantRolesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAllTenantRolesResponseBody) GoString() string {
	return s.String()
}

func (s *ListAllTenantRolesResponseBody) GetData() *ListAllTenantRolesResponseBodyData {
	return s.Data
}

func (s *ListAllTenantRolesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAllTenantRolesResponseBody) SetData(v *ListAllTenantRolesResponseBodyData) *ListAllTenantRolesResponseBody {
	s.Data = v
	return s
}

func (s *ListAllTenantRolesResponseBody) SetRequestId(v string) *ListAllTenantRolesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAllTenantRolesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAllTenantRolesResponseBodyData struct {
	// The existing roles in the tenant.
	Roles []*ListAllTenantRolesResponseBodyDataRoles `json:"roles,omitempty" xml:"roles,omitempty" type:"Repeated"`
}

func (s ListAllTenantRolesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListAllTenantRolesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListAllTenantRolesResponseBodyData) GetRoles() []*ListAllTenantRolesResponseBodyDataRoles {
	return s.Roles
}

func (s *ListAllTenantRolesResponseBodyData) SetRoles(v []*ListAllTenantRolesResponseBodyDataRoles) *ListAllTenantRolesResponseBodyData {
	s.Roles = v
	return s
}

func (s *ListAllTenantRolesResponseBodyData) Validate() error {
	if s.Roles != nil {
		for _, item := range s.Roles {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAllTenantRolesResponseBodyDataRoles struct {
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	Acl *ListAllTenantRolesResponseBodyDataRolesAcl `json:"acl,omitempty" xml:"acl,omitempty" type:"Struct"`
	// The name of the tenant role. You can query the name by calling ListAllTenantRoles.
	//
	// example:
	//
	// example_reader
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. Query policies by calling GetTenantRolePolicy.
	//
	// example:
	//
	// null
	Policy *string `json:"policy,omitempty" xml:"policy,omitempty"`
	// The role type. A value of admin indicates an administrator role, and a value of resource indicates a resource role.
	//
	// example:
	//
	// resource
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListAllTenantRolesResponseBodyDataRoles) String() string {
	return dara.Prettify(s)
}

func (s ListAllTenantRolesResponseBodyDataRoles) GoString() string {
	return s.String()
}

func (s *ListAllTenantRolesResponseBodyDataRoles) GetAcl() *ListAllTenantRolesResponseBodyDataRolesAcl {
	return s.Acl
}

func (s *ListAllTenantRolesResponseBodyDataRoles) GetName() *string {
	return s.Name
}

func (s *ListAllTenantRolesResponseBodyDataRoles) GetPolicy() *string {
	return s.Policy
}

func (s *ListAllTenantRolesResponseBodyDataRoles) GetType() *string {
	return s.Type
}

func (s *ListAllTenantRolesResponseBodyDataRoles) SetAcl(v *ListAllTenantRolesResponseBodyDataRolesAcl) *ListAllTenantRolesResponseBodyDataRoles {
	s.Acl = v
	return s
}

func (s *ListAllTenantRolesResponseBodyDataRoles) SetName(v string) *ListAllTenantRolesResponseBodyDataRoles {
	s.Name = &v
	return s
}

func (s *ListAllTenantRolesResponseBodyDataRoles) SetPolicy(v string) *ListAllTenantRolesResponseBodyDataRoles {
	s.Policy = &v
	return s
}

func (s *ListAllTenantRolesResponseBodyDataRoles) SetType(v string) *ListAllTenantRolesResponseBodyDataRoles {
	s.Type = &v
	return s
}

func (s *ListAllTenantRolesResponseBodyDataRoles) Validate() error {
	if s.Acl != nil {
		if err := s.Acl.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAllTenantRolesResponseBodyDataRolesAcl struct {
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	Function []*ListAllTenantRolesResponseBodyDataRolesAclFunction `json:"function,omitempty" xml:"function,omitempty" type:"Repeated"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	Instance []*ListAllTenantRolesResponseBodyDataRolesAclInstance `json:"instance,omitempty" xml:"instance,omitempty" type:"Repeated"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	Package []*ListAllTenantRolesResponseBodyDataRolesAclPackage `json:"package,omitempty" xml:"package,omitempty" type:"Repeated"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	Project []*ListAllTenantRolesResponseBodyDataRolesAclProject `json:"project,omitempty" xml:"project,omitempty" type:"Repeated"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	Resource []*ListAllTenantRolesResponseBodyDataRolesAclResource `json:"resource,omitempty" xml:"resource,omitempty" type:"Repeated"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	Table []*ListAllTenantRolesResponseBodyDataRolesAclTable `json:"table,omitempty" xml:"table,omitempty" type:"Repeated"`
}

func (s ListAllTenantRolesResponseBodyDataRolesAcl) String() string {
	return dara.Prettify(s)
}

func (s ListAllTenantRolesResponseBodyDataRolesAcl) GoString() string {
	return s.String()
}

func (s *ListAllTenantRolesResponseBodyDataRolesAcl) GetFunction() []*ListAllTenantRolesResponseBodyDataRolesAclFunction {
	return s.Function
}

func (s *ListAllTenantRolesResponseBodyDataRolesAcl) GetInstance() []*ListAllTenantRolesResponseBodyDataRolesAclInstance {
	return s.Instance
}

func (s *ListAllTenantRolesResponseBodyDataRolesAcl) GetPackage() []*ListAllTenantRolesResponseBodyDataRolesAclPackage {
	return s.Package
}

func (s *ListAllTenantRolesResponseBodyDataRolesAcl) GetProject() []*ListAllTenantRolesResponseBodyDataRolesAclProject {
	return s.Project
}

func (s *ListAllTenantRolesResponseBodyDataRolesAcl) GetResource() []*ListAllTenantRolesResponseBodyDataRolesAclResource {
	return s.Resource
}

func (s *ListAllTenantRolesResponseBodyDataRolesAcl) GetTable() []*ListAllTenantRolesResponseBodyDataRolesAclTable {
	return s.Table
}

func (s *ListAllTenantRolesResponseBodyDataRolesAcl) SetFunction(v []*ListAllTenantRolesResponseBodyDataRolesAclFunction) *ListAllTenantRolesResponseBodyDataRolesAcl {
	s.Function = v
	return s
}

func (s *ListAllTenantRolesResponseBodyDataRolesAcl) SetInstance(v []*ListAllTenantRolesResponseBodyDataRolesAclInstance) *ListAllTenantRolesResponseBodyDataRolesAcl {
	s.Instance = v
	return s
}

func (s *ListAllTenantRolesResponseBodyDataRolesAcl) SetPackage(v []*ListAllTenantRolesResponseBodyDataRolesAclPackage) *ListAllTenantRolesResponseBodyDataRolesAcl {
	s.Package = v
	return s
}

func (s *ListAllTenantRolesResponseBodyDataRolesAcl) SetProject(v []*ListAllTenantRolesResponseBodyDataRolesAclProject) *ListAllTenantRolesResponseBodyDataRolesAcl {
	s.Project = v
	return s
}

func (s *ListAllTenantRolesResponseBodyDataRolesAcl) SetResource(v []*ListAllTenantRolesResponseBodyDataRolesAclResource) *ListAllTenantRolesResponseBodyDataRolesAcl {
	s.Resource = v
	return s
}

func (s *ListAllTenantRolesResponseBodyDataRolesAcl) SetTable(v []*ListAllTenantRolesResponseBodyDataRolesAclTable) *ListAllTenantRolesResponseBodyDataRolesAcl {
	s.Table = v
	return s
}

func (s *ListAllTenantRolesResponseBodyDataRolesAcl) Validate() error {
	if s.Function != nil {
		for _, item := range s.Function {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Instance != nil {
		for _, item := range s.Instance {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Package != nil {
		for _, item := range s.Package {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Project != nil {
		for _, item := range s.Project {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Resource != nil {
		for _, item := range s.Resource {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Table != nil {
		for _, item := range s.Table {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAllTenantRolesResponseBodyDataRolesAclFunction struct {
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	Actions []*string `json:"actions,omitempty" xml:"actions,omitempty" type:"Repeated"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// null
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s ListAllTenantRolesResponseBodyDataRolesAclFunction) String() string {
	return dara.Prettify(s)
}

func (s ListAllTenantRolesResponseBodyDataRolesAclFunction) GoString() string {
	return s.String()
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclFunction) GetActions() []*string {
	return s.Actions
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclFunction) GetName() *string {
	return s.Name
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclFunction) SetActions(v []*string) *ListAllTenantRolesResponseBodyDataRolesAclFunction {
	s.Actions = v
	return s
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclFunction) SetName(v string) *ListAllTenantRolesResponseBodyDataRolesAclFunction {
	s.Name = &v
	return s
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclFunction) Validate() error {
	return dara.Validate(s)
}

type ListAllTenantRolesResponseBodyDataRolesAclInstance struct {
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	Actions []*string `json:"actions,omitempty" xml:"actions,omitempty" type:"Repeated"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// null
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s ListAllTenantRolesResponseBodyDataRolesAclInstance) String() string {
	return dara.Prettify(s)
}

func (s ListAllTenantRolesResponseBodyDataRolesAclInstance) GoString() string {
	return s.String()
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclInstance) GetActions() []*string {
	return s.Actions
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclInstance) GetName() *string {
	return s.Name
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclInstance) SetActions(v []*string) *ListAllTenantRolesResponseBodyDataRolesAclInstance {
	s.Actions = v
	return s
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclInstance) SetName(v string) *ListAllTenantRolesResponseBodyDataRolesAclInstance {
	s.Name = &v
	return s
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclInstance) Validate() error {
	return dara.Validate(s)
}

type ListAllTenantRolesResponseBodyDataRolesAclPackage struct {
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	Actions []*string `json:"actions,omitempty" xml:"actions,omitempty" type:"Repeated"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// null
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s ListAllTenantRolesResponseBodyDataRolesAclPackage) String() string {
	return dara.Prettify(s)
}

func (s ListAllTenantRolesResponseBodyDataRolesAclPackage) GoString() string {
	return s.String()
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclPackage) GetActions() []*string {
	return s.Actions
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclPackage) GetName() *string {
	return s.Name
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclPackage) SetActions(v []*string) *ListAllTenantRolesResponseBodyDataRolesAclPackage {
	s.Actions = v
	return s
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclPackage) SetName(v string) *ListAllTenantRolesResponseBodyDataRolesAclPackage {
	s.Name = &v
	return s
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclPackage) Validate() error {
	return dara.Validate(s)
}

type ListAllTenantRolesResponseBodyDataRolesAclProject struct {
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	Actions []*string `json:"actions,omitempty" xml:"actions,omitempty" type:"Repeated"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// null
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s ListAllTenantRolesResponseBodyDataRolesAclProject) String() string {
	return dara.Prettify(s)
}

func (s ListAllTenantRolesResponseBodyDataRolesAclProject) GoString() string {
	return s.String()
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclProject) GetActions() []*string {
	return s.Actions
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclProject) GetName() *string {
	return s.Name
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclProject) SetActions(v []*string) *ListAllTenantRolesResponseBodyDataRolesAclProject {
	s.Actions = v
	return s
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclProject) SetName(v string) *ListAllTenantRolesResponseBodyDataRolesAclProject {
	s.Name = &v
	return s
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclProject) Validate() error {
	return dara.Validate(s)
}

type ListAllTenantRolesResponseBodyDataRolesAclResource struct {
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	Actions []*string `json:"actions,omitempty" xml:"actions,omitempty" type:"Repeated"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// null
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s ListAllTenantRolesResponseBodyDataRolesAclResource) String() string {
	return dara.Prettify(s)
}

func (s ListAllTenantRolesResponseBodyDataRolesAclResource) GoString() string {
	return s.String()
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclResource) GetActions() []*string {
	return s.Actions
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclResource) GetName() *string {
	return s.Name
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclResource) SetActions(v []*string) *ListAllTenantRolesResponseBodyDataRolesAclResource {
	s.Actions = v
	return s
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclResource) SetName(v string) *ListAllTenantRolesResponseBodyDataRolesAclResource {
	s.Name = &v
	return s
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclResource) Validate() error {
	return dara.Validate(s)
}

type ListAllTenantRolesResponseBodyDataRolesAclTable struct {
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	Actions []*string `json:"actions,omitempty" xml:"actions,omitempty" type:"Repeated"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// null
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s ListAllTenantRolesResponseBodyDataRolesAclTable) String() string {
	return dara.Prettify(s)
}

func (s ListAllTenantRolesResponseBodyDataRolesAclTable) GoString() string {
	return s.String()
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclTable) GetActions() []*string {
	return s.Actions
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclTable) GetName() *string {
	return s.Name
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclTable) SetActions(v []*string) *ListAllTenantRolesResponseBodyDataRolesAclTable {
	s.Actions = v
	return s
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclTable) SetName(v string) *ListAllTenantRolesResponseBodyDataRolesAclTable {
	s.Name = &v
	return s
}

func (s *ListAllTenantRolesResponseBodyDataRolesAclTable) Validate() error {
	return dara.Validate(s)
}
