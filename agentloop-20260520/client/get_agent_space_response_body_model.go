// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentSpaceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAgentSpace(v string) *GetAgentSpaceResponseBody
	GetAgentSpace() *string
	SetCmsWorkspace(v string) *GetAgentSpaceResponseBody
	GetCmsWorkspace() *string
	SetCmsWorkspaceBindType(v string) *GetAgentSpaceResponseBody
	GetCmsWorkspaceBindType() *string
	SetCreateTime(v string) *GetAgentSpaceResponseBody
	GetCreateTime() *string
	SetDescription(v string) *GetAgentSpaceResponseBody
	GetDescription() *string
	SetMseNamespace(v *GetAgentSpaceResponseBodyMseNamespace) *GetAgentSpaceResponseBody
	GetMseNamespace() *GetAgentSpaceResponseBodyMseNamespace
	SetRegionId(v string) *GetAgentSpaceResponseBody
	GetRegionId() *string
	SetRequestId(v string) *GetAgentSpaceResponseBody
	GetRequestId() *string
	SetResourceGroupId(v string) *GetAgentSpaceResponseBody
	GetResourceGroupId() *string
	SetSlsProject(v string) *GetAgentSpaceResponseBody
	GetSlsProject() *string
	SetTags(v []*GetAgentSpaceResponseBodyTags) *GetAgentSpaceResponseBody
	GetTags() []*GetAgentSpaceResponseBodyTags
	SetUpdateTime(v string) *GetAgentSpaceResponseBody
	GetUpdateTime() *string
}

type GetAgentSpaceResponseBody struct {
	// The name of the AgentSpace.
	//
	// example:
	//
	// test-agent-space
	AgentSpace *string `json:"agentSpace,omitempty" xml:"agentSpace,omitempty"`
	// The CMS workspace.
	//
	// example:
	//
	// test-cms-workspace
	CmsWorkspace *string `json:"cmsWorkspace,omitempty" xml:"cmsWorkspace,omitempty"`
	// The binding type of the CloudMonitor 2.0 workspace.
	//
	// example:
	//
	// AutoCreated
	CmsWorkspaceBindType *string `json:"cmsWorkspaceBindType,omitempty" xml:"cmsWorkspaceBindType,omitempty"`
	// The creation time.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mm:ssZ
	//
	// example:
	//
	// 2026-05-05T12:39:36Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The description.
	//
	// example:
	//
	// test
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The MSE namespace.
	MseNamespace *GetAgentSpaceResponseBodyMseNamespace `json:"mseNamespace,omitempty" xml:"mseNamespace,omitempty" type:"Struct"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// D0173835-9E0F-508F-8BFA-9F556E59C302
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-acfmzmhzoaad5oq
	ResourceGroupId *string `json:"resourceGroupId,omitempty" xml:"resourceGroupId,omitempty"`
	// The name of the Simple Log Service project.
	//
	// example:
	//
	// default-cms-1837787111545040-cn-beijing
	SlsProject *string `json:"slsProject,omitempty" xml:"slsProject,omitempty"`
	// The complete standard tags of the active AgentSpace in the current region. An empty array is returned if it is confirmed that no tags exist. This field is omitted if the AgentSpace is not active or the tags cannot be determined. The omission of this field does not indicate that no tags exist.
	//
	// example:
	//
	// [{"key":"env","value":"test"}]
	Tags []*GetAgentSpaceResponseBodyTags `json:"tags,omitempty" xml:"tags,omitempty" type:"Repeated"`
	// The update time.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mm:ssZ
	//
	// example:
	//
	// 2025-10-20T02:28:14Z
	UpdateTime *string `json:"updateTime,omitempty" xml:"updateTime,omitempty"`
}

func (s GetAgentSpaceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAgentSpaceResponseBody) GoString() string {
	return s.String()
}

func (s *GetAgentSpaceResponseBody) GetAgentSpace() *string {
	return s.AgentSpace
}

func (s *GetAgentSpaceResponseBody) GetCmsWorkspace() *string {
	return s.CmsWorkspace
}

func (s *GetAgentSpaceResponseBody) GetCmsWorkspaceBindType() *string {
	return s.CmsWorkspaceBindType
}

func (s *GetAgentSpaceResponseBody) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetAgentSpaceResponseBody) GetDescription() *string {
	return s.Description
}

func (s *GetAgentSpaceResponseBody) GetMseNamespace() *GetAgentSpaceResponseBodyMseNamespace {
	return s.MseNamespace
}

func (s *GetAgentSpaceResponseBody) GetRegionId() *string {
	return s.RegionId
}

func (s *GetAgentSpaceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAgentSpaceResponseBody) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *GetAgentSpaceResponseBody) GetSlsProject() *string {
	return s.SlsProject
}

func (s *GetAgentSpaceResponseBody) GetTags() []*GetAgentSpaceResponseBodyTags {
	return s.Tags
}

func (s *GetAgentSpaceResponseBody) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *GetAgentSpaceResponseBody) SetAgentSpace(v string) *GetAgentSpaceResponseBody {
	s.AgentSpace = &v
	return s
}

func (s *GetAgentSpaceResponseBody) SetCmsWorkspace(v string) *GetAgentSpaceResponseBody {
	s.CmsWorkspace = &v
	return s
}

func (s *GetAgentSpaceResponseBody) SetCmsWorkspaceBindType(v string) *GetAgentSpaceResponseBody {
	s.CmsWorkspaceBindType = &v
	return s
}

func (s *GetAgentSpaceResponseBody) SetCreateTime(v string) *GetAgentSpaceResponseBody {
	s.CreateTime = &v
	return s
}

func (s *GetAgentSpaceResponseBody) SetDescription(v string) *GetAgentSpaceResponseBody {
	s.Description = &v
	return s
}

func (s *GetAgentSpaceResponseBody) SetMseNamespace(v *GetAgentSpaceResponseBodyMseNamespace) *GetAgentSpaceResponseBody {
	s.MseNamespace = v
	return s
}

func (s *GetAgentSpaceResponseBody) SetRegionId(v string) *GetAgentSpaceResponseBody {
	s.RegionId = &v
	return s
}

func (s *GetAgentSpaceResponseBody) SetRequestId(v string) *GetAgentSpaceResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAgentSpaceResponseBody) SetResourceGroupId(v string) *GetAgentSpaceResponseBody {
	s.ResourceGroupId = &v
	return s
}

func (s *GetAgentSpaceResponseBody) SetSlsProject(v string) *GetAgentSpaceResponseBody {
	s.SlsProject = &v
	return s
}

func (s *GetAgentSpaceResponseBody) SetTags(v []*GetAgentSpaceResponseBodyTags) *GetAgentSpaceResponseBody {
	s.Tags = v
	return s
}

func (s *GetAgentSpaceResponseBody) SetUpdateTime(v string) *GetAgentSpaceResponseBody {
	s.UpdateTime = &v
	return s
}

func (s *GetAgentSpaceResponseBody) Validate() error {
	if s.MseNamespace != nil {
		if err := s.MseNamespace.Validate(); err != nil {
			return err
		}
	}
	if s.Tags != nil {
		for _, item := range s.Tags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetAgentSpaceResponseBodyMseNamespace struct {
	// The attach type of the MSE namespace. AutoCreated indicates automatic creation by AgentLoop. UserSelected indicates that an existing namespace is selected and attached when the AgentSpace is created.
	//
	// example:
	//
	// AutoCreated
	BindType *string `json:"bindType,omitempty" xml:"bindType,omitempty"`
	// The ID of the MSE namespace.
	//
	// example:
	//
	// emr-dataware
	NamespaceId *string `json:"namespaceId,omitempty" xml:"namespaceId,omitempty"`
	// The name of the MSE namespace.
	//
	// example:
	//
	// terraform-alicloud-modules
	NamespaceName *string `json:"namespaceName,omitempty" xml:"namespaceName,omitempty"`
}

func (s GetAgentSpaceResponseBodyMseNamespace) String() string {
	return dara.Prettify(s)
}

func (s GetAgentSpaceResponseBodyMseNamespace) GoString() string {
	return s.String()
}

func (s *GetAgentSpaceResponseBodyMseNamespace) GetBindType() *string {
	return s.BindType
}

func (s *GetAgentSpaceResponseBodyMseNamespace) GetNamespaceId() *string {
	return s.NamespaceId
}

func (s *GetAgentSpaceResponseBodyMseNamespace) GetNamespaceName() *string {
	return s.NamespaceName
}

func (s *GetAgentSpaceResponseBodyMseNamespace) SetBindType(v string) *GetAgentSpaceResponseBodyMseNamespace {
	s.BindType = &v
	return s
}

func (s *GetAgentSpaceResponseBodyMseNamespace) SetNamespaceId(v string) *GetAgentSpaceResponseBodyMseNamespace {
	s.NamespaceId = &v
	return s
}

func (s *GetAgentSpaceResponseBodyMseNamespace) SetNamespaceName(v string) *GetAgentSpaceResponseBodyMseNamespace {
	s.NamespaceName = &v
	return s
}

func (s *GetAgentSpaceResponseBodyMseNamespace) Validate() error {
	return dara.Validate(s)
}

type GetAgentSpaceResponseBodyTags struct {
	// The tag key.
	//
	// example:
	//
	// env
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The tag value, which can be an empty string.
	//
	// example:
	//
	// test
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s GetAgentSpaceResponseBodyTags) String() string {
	return dara.Prettify(s)
}

func (s GetAgentSpaceResponseBodyTags) GoString() string {
	return s.String()
}

func (s *GetAgentSpaceResponseBodyTags) GetKey() *string {
	return s.Key
}

func (s *GetAgentSpaceResponseBodyTags) GetValue() *string {
	return s.Value
}

func (s *GetAgentSpaceResponseBodyTags) SetKey(v string) *GetAgentSpaceResponseBodyTags {
	s.Key = &v
	return s
}

func (s *GetAgentSpaceResponseBodyTags) SetValue(v string) *GetAgentSpaceResponseBodyTags {
	s.Value = &v
	return s
}

func (s *GetAgentSpaceResponseBodyTags) Validate() error {
	return dara.Validate(s)
}
