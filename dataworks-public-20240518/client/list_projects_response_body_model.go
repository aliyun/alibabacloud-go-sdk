// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListProjectsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPagingInfo(v *ListProjectsResponseBodyPagingInfo) *ListProjectsResponseBody
	GetPagingInfo() *ListProjectsResponseBodyPagingInfo
	SetRequestId(v string) *ListProjectsResponseBody
	GetRequestId() *string
}

type ListProjectsResponseBody struct {
	// The pagination information.
	PagingInfo *ListProjectsResponseBodyPagingInfo `json:"PagingInfo,omitempty" xml:"PagingInfo,omitempty" type:"Struct"`
	// The request ID. You can use the ID to locate logs and troubleshoot issues.
	//
	// example:
	//
	// 6D24AD9A-652F-59E2-AC1F-05029300F8A4
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListProjectsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListProjectsResponseBody) GoString() string {
	return s.String()
}

func (s *ListProjectsResponseBody) GetPagingInfo() *ListProjectsResponseBodyPagingInfo {
	return s.PagingInfo
}

func (s *ListProjectsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListProjectsResponseBody) SetPagingInfo(v *ListProjectsResponseBodyPagingInfo) *ListProjectsResponseBody {
	s.PagingInfo = v
	return s
}

func (s *ListProjectsResponseBody) SetRequestId(v string) *ListProjectsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListProjectsResponseBody) Validate() error {
	if s.PagingInfo != nil {
		if err := s.PagingInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListProjectsResponseBodyPagingInfo struct {
	// The page number of the requested data.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The list of workspaces.
	Projects []*ListProjectsResponseBodyPagingInfoProjects `json:"Projects,omitempty" xml:"Projects,omitempty" type:"Repeated"`
	// The total number of entries that meet the conditions.
	//
	// example:
	//
	// 100
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListProjectsResponseBodyPagingInfo) String() string {
	return dara.Prettify(s)
}

func (s ListProjectsResponseBodyPagingInfo) GoString() string {
	return s.String()
}

func (s *ListProjectsResponseBodyPagingInfo) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListProjectsResponseBodyPagingInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListProjectsResponseBodyPagingInfo) GetProjects() []*ListProjectsResponseBodyPagingInfoProjects {
	return s.Projects
}

func (s *ListProjectsResponseBodyPagingInfo) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListProjectsResponseBodyPagingInfo) SetPageNumber(v int32) *ListProjectsResponseBodyPagingInfo {
	s.PageNumber = &v
	return s
}

func (s *ListProjectsResponseBodyPagingInfo) SetPageSize(v int32) *ListProjectsResponseBodyPagingInfo {
	s.PageSize = &v
	return s
}

func (s *ListProjectsResponseBodyPagingInfo) SetProjects(v []*ListProjectsResponseBodyPagingInfoProjects) *ListProjectsResponseBodyPagingInfo {
	s.Projects = v
	return s
}

func (s *ListProjectsResponseBodyPagingInfo) SetTotalCount(v int32) *ListProjectsResponseBodyPagingInfo {
	s.TotalCount = &v
	return s
}

func (s *ListProjectsResponseBodyPagingInfo) Validate() error {
	if s.Projects != nil {
		for _, item := range s.Projects {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListProjectsResponseBodyPagingInfoProjects struct {
	// The ID of the Alibaba Cloud resource group to which the workspace belongs.
	//
	// example:
	//
	// rg-acfmzbn7pti3zfa
	AliyunResourceGroupId *string `json:"AliyunResourceGroupId,omitempty" xml:"AliyunResourceGroupId,omitempty"`
	// The tags.
	AliyunResourceTags []*ListProjectsResponseBodyPagingInfoProjectsAliyunResourceTags `json:"AliyunResourceTags,omitempty" xml:"AliyunResourceTags,omitempty" type:"Repeated"`
	// The workspace description.
	//
	// example:
	//
	// Financial analysis group project data development
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Indicates whether the development environment is enabled. Valid values:
	//
	// - true: The development environment is enabled. The workspace supports the isolation of the development and production environments.
	//
	// - false: The development environment is disabled. Only the production environment is used.
	//
	// example:
	//
	// true
	DevEnvironmentEnabled *bool `json:"DevEnvironmentEnabled,omitempty" xml:"DevEnvironmentEnabled,omitempty"`
	// Indicates whether the development role is disabled. Valid values:
	//
	// - false: The development role is enabled.
	//
	// - true: The development role is disabled.
	//
	// example:
	//
	// false
	DevRoleDisabled *bool `json:"DevRoleDisabled,omitempty" xml:"DevRoleDisabled,omitempty"`
	// The display name of the workspace.
	//
	// example:
	//
	// Sora financial analysis
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The workspace ID.
	//
	// example:
	//
	// 123456
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The workspace name.
	//
	// example:
	//
	// sora_finance
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The user ID of the workspace owner, which is the Alibaba Cloud account ID.
	//
	// example:
	//
	// 123532153125
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// Indicates whether PAI node scheduling is enabled. Valid values:
	//
	// - true: PAI node scheduling is enabled. You can create machine learning (PAI) nodes in the DataWorks workspace and run them on a recurring schedule based on the node configurations.
	//
	// - false: PAI node scheduling is disabled.
	//
	// example:
	//
	// true
	PaiTaskEnabled *bool `json:"PaiTaskEnabled,omitempty" xml:"PaiTaskEnabled,omitempty"`
	// The workspace status. Valid values:
	//
	// - Available: The workspace runs normally.
	//
	// - Initializing: The workspace is being initialized.
	//
	// - InitFailed: The workspace fails to be initialized.
	//
	// - Forbidden: The workspace is manually disabled.
	//
	// - Deleting: The workspace is being deleted.
	//
	// - DeleteFailed: The workspace fails to be deleted.
	//
	// - Frozen: The workspace is frozen due to an overdue payment.
	//
	// - Updating: The workspace is being updated.
	//
	// - UpdateFailed: The workspace fails to be updated.
	//
	// example:
	//
	// Available
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListProjectsResponseBodyPagingInfoProjects) String() string {
	return dara.Prettify(s)
}

func (s ListProjectsResponseBodyPagingInfoProjects) GoString() string {
	return s.String()
}

func (s *ListProjectsResponseBodyPagingInfoProjects) GetAliyunResourceGroupId() *string {
	return s.AliyunResourceGroupId
}

func (s *ListProjectsResponseBodyPagingInfoProjects) GetAliyunResourceTags() []*ListProjectsResponseBodyPagingInfoProjectsAliyunResourceTags {
	return s.AliyunResourceTags
}

func (s *ListProjectsResponseBodyPagingInfoProjects) GetDescription() *string {
	return s.Description
}

func (s *ListProjectsResponseBodyPagingInfoProjects) GetDevEnvironmentEnabled() *bool {
	return s.DevEnvironmentEnabled
}

func (s *ListProjectsResponseBodyPagingInfoProjects) GetDevRoleDisabled() *bool {
	return s.DevRoleDisabled
}

func (s *ListProjectsResponseBodyPagingInfoProjects) GetDisplayName() *string {
	return s.DisplayName
}

func (s *ListProjectsResponseBodyPagingInfoProjects) GetId() *int64 {
	return s.Id
}

func (s *ListProjectsResponseBodyPagingInfoProjects) GetName() *string {
	return s.Name
}

func (s *ListProjectsResponseBodyPagingInfoProjects) GetOwner() *string {
	return s.Owner
}

func (s *ListProjectsResponseBodyPagingInfoProjects) GetPaiTaskEnabled() *bool {
	return s.PaiTaskEnabled
}

func (s *ListProjectsResponseBodyPagingInfoProjects) GetStatus() *string {
	return s.Status
}

func (s *ListProjectsResponseBodyPagingInfoProjects) SetAliyunResourceGroupId(v string) *ListProjectsResponseBodyPagingInfoProjects {
	s.AliyunResourceGroupId = &v
	return s
}

func (s *ListProjectsResponseBodyPagingInfoProjects) SetAliyunResourceTags(v []*ListProjectsResponseBodyPagingInfoProjectsAliyunResourceTags) *ListProjectsResponseBodyPagingInfoProjects {
	s.AliyunResourceTags = v
	return s
}

func (s *ListProjectsResponseBodyPagingInfoProjects) SetDescription(v string) *ListProjectsResponseBodyPagingInfoProjects {
	s.Description = &v
	return s
}

func (s *ListProjectsResponseBodyPagingInfoProjects) SetDevEnvironmentEnabled(v bool) *ListProjectsResponseBodyPagingInfoProjects {
	s.DevEnvironmentEnabled = &v
	return s
}

func (s *ListProjectsResponseBodyPagingInfoProjects) SetDevRoleDisabled(v bool) *ListProjectsResponseBodyPagingInfoProjects {
	s.DevRoleDisabled = &v
	return s
}

func (s *ListProjectsResponseBodyPagingInfoProjects) SetDisplayName(v string) *ListProjectsResponseBodyPagingInfoProjects {
	s.DisplayName = &v
	return s
}

func (s *ListProjectsResponseBodyPagingInfoProjects) SetId(v int64) *ListProjectsResponseBodyPagingInfoProjects {
	s.Id = &v
	return s
}

func (s *ListProjectsResponseBodyPagingInfoProjects) SetName(v string) *ListProjectsResponseBodyPagingInfoProjects {
	s.Name = &v
	return s
}

func (s *ListProjectsResponseBodyPagingInfoProjects) SetOwner(v string) *ListProjectsResponseBodyPagingInfoProjects {
	s.Owner = &v
	return s
}

func (s *ListProjectsResponseBodyPagingInfoProjects) SetPaiTaskEnabled(v bool) *ListProjectsResponseBodyPagingInfoProjects {
	s.PaiTaskEnabled = &v
	return s
}

func (s *ListProjectsResponseBodyPagingInfoProjects) SetStatus(v string) *ListProjectsResponseBodyPagingInfoProjects {
	s.Status = &v
	return s
}

func (s *ListProjectsResponseBodyPagingInfoProjects) Validate() error {
	if s.AliyunResourceTags != nil {
		for _, item := range s.AliyunResourceTags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListProjectsResponseBodyPagingInfoProjectsAliyunResourceTags struct {
	// The tag key.
	//
	// example:
	//
	// batch
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value.
	//
	// example:
	//
	// blue
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListProjectsResponseBodyPagingInfoProjectsAliyunResourceTags) String() string {
	return dara.Prettify(s)
}

func (s ListProjectsResponseBodyPagingInfoProjectsAliyunResourceTags) GoString() string {
	return s.String()
}

func (s *ListProjectsResponseBodyPagingInfoProjectsAliyunResourceTags) GetKey() *string {
	return s.Key
}

func (s *ListProjectsResponseBodyPagingInfoProjectsAliyunResourceTags) GetValue() *string {
	return s.Value
}

func (s *ListProjectsResponseBodyPagingInfoProjectsAliyunResourceTags) SetKey(v string) *ListProjectsResponseBodyPagingInfoProjectsAliyunResourceTags {
	s.Key = &v
	return s
}

func (s *ListProjectsResponseBodyPagingInfoProjectsAliyunResourceTags) SetValue(v string) *ListProjectsResponseBodyPagingInfoProjectsAliyunResourceTags {
	s.Value = &v
	return s
}

func (s *ListProjectsResponseBodyPagingInfoProjectsAliyunResourceTags) Validate() error {
	return dara.Validate(s)
}
