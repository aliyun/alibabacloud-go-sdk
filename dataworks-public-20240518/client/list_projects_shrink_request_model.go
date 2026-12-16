// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListProjectsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAliyunResourceGroupId(v string) *ListProjectsShrinkRequest
	GetAliyunResourceGroupId() *string
	SetAliyunResourceTagsShrink(v string) *ListProjectsShrinkRequest
	GetAliyunResourceTagsShrink() *string
	SetDevEnvironmentEnabled(v bool) *ListProjectsShrinkRequest
	GetDevEnvironmentEnabled() *bool
	SetDevRoleDisabled(v bool) *ListProjectsShrinkRequest
	GetDevRoleDisabled() *bool
	SetIdsShrink(v string) *ListProjectsShrinkRequest
	GetIdsShrink() *string
	SetNamesShrink(v string) *ListProjectsShrinkRequest
	GetNamesShrink() *string
	SetPageNumber(v int32) *ListProjectsShrinkRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListProjectsShrinkRequest
	GetPageSize() *int32
	SetPaiTaskEnabled(v bool) *ListProjectsShrinkRequest
	GetPaiTaskEnabled() *bool
	SetStatus(v string) *ListProjectsShrinkRequest
	GetStatus() *string
}

type ListProjectsShrinkRequest struct {
	// The ID of the Alibaba Cloud resource group to which the workspace belongs. You can log on to the [Resource Management console](https://resourcemanager.console.aliyun.com/resource-groups) and go to the Resource Groups page to obtain the ID. You can use this parameter to query the details of workspaces that belong to the specified resource group.
	//
	// example:
	//
	// rg-acfmzbn****
	AliyunResourceGroupId *string `json:"AliyunResourceGroupId,omitempty" xml:"AliyunResourceGroupId,omitempty"`
	// The list of tags. You can use this parameter to query the details of workspaces that have any of the specified tag key-value pairs.
	AliyunResourceTagsShrink *string `json:"AliyunResourceTags,omitempty" xml:"AliyunResourceTags,omitempty"`
	// Specifies whether to query only standard mode workspaces. If you set this parameter to `true`, only workspaces with an independent development environment enabled are returned. If you set this parameter to `false` or leave it empty, workspaces in both modes are returned.
	//
	// example:
	//
	// true
	DevEnvironmentEnabled *bool `json:"DevEnvironmentEnabled,omitempty" xml:"DevEnvironmentEnabled,omitempty"`
	// Specifies whether the development role is disabled. Valid values:
	//
	// - false: The development role is enabled. This is the default value.
	//
	// - true: The development role is disabled.
	//
	// You can use this parameter to query the details of workspaces based on whether the development role is enabled or disabled.
	//
	// example:
	//
	// false
	DevRoleDisabled *bool `json:"DevRoleDisabled,omitempty" xml:"DevRoleDisabled,omitempty"`
	// The IDs of the DataWorks workspaces. You can use this parameter to query the details of specific workspaces by their IDs.
	IdsShrink *string `json:"Ids,omitempty" xml:"Ids,omitempty"`
	// The names of the DataWorks workspaces. You can use this parameter to query the details of specific workspaces by their names.
	NamesShrink *string `json:"Names,omitempty" xml:"Names,omitempty"`
	// The page number of the requested data.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Default value: 10. Maximum value: 100.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Specifies whether to query only workspaces with PAI node scheduling enabled. If you set this parameter to `true`, only workspaces with this feature enabled are returned. If you set this parameter to `false` or leave it empty, a conditional query is performed based on other conditions.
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
	// You can use this parameter to query the details of workspaces that are in the specified status.
	//
	// example:
	//
	// Available
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListProjectsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListProjectsShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListProjectsShrinkRequest) GetAliyunResourceGroupId() *string {
	return s.AliyunResourceGroupId
}

func (s *ListProjectsShrinkRequest) GetAliyunResourceTagsShrink() *string {
	return s.AliyunResourceTagsShrink
}

func (s *ListProjectsShrinkRequest) GetDevEnvironmentEnabled() *bool {
	return s.DevEnvironmentEnabled
}

func (s *ListProjectsShrinkRequest) GetDevRoleDisabled() *bool {
	return s.DevRoleDisabled
}

func (s *ListProjectsShrinkRequest) GetIdsShrink() *string {
	return s.IdsShrink
}

func (s *ListProjectsShrinkRequest) GetNamesShrink() *string {
	return s.NamesShrink
}

func (s *ListProjectsShrinkRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListProjectsShrinkRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListProjectsShrinkRequest) GetPaiTaskEnabled() *bool {
	return s.PaiTaskEnabled
}

func (s *ListProjectsShrinkRequest) GetStatus() *string {
	return s.Status
}

func (s *ListProjectsShrinkRequest) SetAliyunResourceGroupId(v string) *ListProjectsShrinkRequest {
	s.AliyunResourceGroupId = &v
	return s
}

func (s *ListProjectsShrinkRequest) SetAliyunResourceTagsShrink(v string) *ListProjectsShrinkRequest {
	s.AliyunResourceTagsShrink = &v
	return s
}

func (s *ListProjectsShrinkRequest) SetDevEnvironmentEnabled(v bool) *ListProjectsShrinkRequest {
	s.DevEnvironmentEnabled = &v
	return s
}

func (s *ListProjectsShrinkRequest) SetDevRoleDisabled(v bool) *ListProjectsShrinkRequest {
	s.DevRoleDisabled = &v
	return s
}

func (s *ListProjectsShrinkRequest) SetIdsShrink(v string) *ListProjectsShrinkRequest {
	s.IdsShrink = &v
	return s
}

func (s *ListProjectsShrinkRequest) SetNamesShrink(v string) *ListProjectsShrinkRequest {
	s.NamesShrink = &v
	return s
}

func (s *ListProjectsShrinkRequest) SetPageNumber(v int32) *ListProjectsShrinkRequest {
	s.PageNumber = &v
	return s
}

func (s *ListProjectsShrinkRequest) SetPageSize(v int32) *ListProjectsShrinkRequest {
	s.PageSize = &v
	return s
}

func (s *ListProjectsShrinkRequest) SetPaiTaskEnabled(v bool) *ListProjectsShrinkRequest {
	s.PaiTaskEnabled = &v
	return s
}

func (s *ListProjectsShrinkRequest) SetStatus(v string) *ListProjectsShrinkRequest {
	s.Status = &v
	return s
}

func (s *ListProjectsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
