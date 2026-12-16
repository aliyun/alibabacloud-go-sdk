// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListProjectsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAliyunResourceGroupId(v string) *ListProjectsRequest
	GetAliyunResourceGroupId() *string
	SetAliyunResourceTags(v []*ListProjectsRequestAliyunResourceTags) *ListProjectsRequest
	GetAliyunResourceTags() []*ListProjectsRequestAliyunResourceTags
	SetDevEnvironmentEnabled(v bool) *ListProjectsRequest
	GetDevEnvironmentEnabled() *bool
	SetDevRoleDisabled(v bool) *ListProjectsRequest
	GetDevRoleDisabled() *bool
	SetIds(v []*int64) *ListProjectsRequest
	GetIds() []*int64
	SetNames(v []*string) *ListProjectsRequest
	GetNames() []*string
	SetPageNumber(v int32) *ListProjectsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListProjectsRequest
	GetPageSize() *int32
	SetPaiTaskEnabled(v bool) *ListProjectsRequest
	GetPaiTaskEnabled() *bool
	SetStatus(v string) *ListProjectsRequest
	GetStatus() *string
}

type ListProjectsRequest struct {
	// The ID of the Alibaba Cloud resource group to which the workspace belongs. You can log on to the [Resource Management console](https://resourcemanager.console.aliyun.com/resource-groups) and go to the Resource Groups page to obtain the ID. You can use this parameter to query the details of workspaces that belong to the specified resource group.
	//
	// example:
	//
	// rg-acfmzbn****
	AliyunResourceGroupId *string `json:"AliyunResourceGroupId,omitempty" xml:"AliyunResourceGroupId,omitempty"`
	// The list of tags. You can use this parameter to query the details of workspaces that have any of the specified tag key-value pairs.
	AliyunResourceTags []*ListProjectsRequestAliyunResourceTags `json:"AliyunResourceTags,omitempty" xml:"AliyunResourceTags,omitempty" type:"Repeated"`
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
	Ids []*int64 `json:"Ids,omitempty" xml:"Ids,omitempty" type:"Repeated"`
	// The names of the DataWorks workspaces. You can use this parameter to query the details of specific workspaces by their names.
	Names []*string `json:"Names,omitempty" xml:"Names,omitempty" type:"Repeated"`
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

func (s ListProjectsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListProjectsRequest) GoString() string {
	return s.String()
}

func (s *ListProjectsRequest) GetAliyunResourceGroupId() *string {
	return s.AliyunResourceGroupId
}

func (s *ListProjectsRequest) GetAliyunResourceTags() []*ListProjectsRequestAliyunResourceTags {
	return s.AliyunResourceTags
}

func (s *ListProjectsRequest) GetDevEnvironmentEnabled() *bool {
	return s.DevEnvironmentEnabled
}

func (s *ListProjectsRequest) GetDevRoleDisabled() *bool {
	return s.DevRoleDisabled
}

func (s *ListProjectsRequest) GetIds() []*int64 {
	return s.Ids
}

func (s *ListProjectsRequest) GetNames() []*string {
	return s.Names
}

func (s *ListProjectsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListProjectsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListProjectsRequest) GetPaiTaskEnabled() *bool {
	return s.PaiTaskEnabled
}

func (s *ListProjectsRequest) GetStatus() *string {
	return s.Status
}

func (s *ListProjectsRequest) SetAliyunResourceGroupId(v string) *ListProjectsRequest {
	s.AliyunResourceGroupId = &v
	return s
}

func (s *ListProjectsRequest) SetAliyunResourceTags(v []*ListProjectsRequestAliyunResourceTags) *ListProjectsRequest {
	s.AliyunResourceTags = v
	return s
}

func (s *ListProjectsRequest) SetDevEnvironmentEnabled(v bool) *ListProjectsRequest {
	s.DevEnvironmentEnabled = &v
	return s
}

func (s *ListProjectsRequest) SetDevRoleDisabled(v bool) *ListProjectsRequest {
	s.DevRoleDisabled = &v
	return s
}

func (s *ListProjectsRequest) SetIds(v []*int64) *ListProjectsRequest {
	s.Ids = v
	return s
}

func (s *ListProjectsRequest) SetNames(v []*string) *ListProjectsRequest {
	s.Names = v
	return s
}

func (s *ListProjectsRequest) SetPageNumber(v int32) *ListProjectsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListProjectsRequest) SetPageSize(v int32) *ListProjectsRequest {
	s.PageSize = &v
	return s
}

func (s *ListProjectsRequest) SetPaiTaskEnabled(v bool) *ListProjectsRequest {
	s.PaiTaskEnabled = &v
	return s
}

func (s *ListProjectsRequest) SetStatus(v string) *ListProjectsRequest {
	s.Status = &v
	return s
}

func (s *ListProjectsRequest) Validate() error {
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

type ListProjectsRequestAliyunResourceTags struct {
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

func (s ListProjectsRequestAliyunResourceTags) String() string {
	return dara.Prettify(s)
}

func (s ListProjectsRequestAliyunResourceTags) GoString() string {
	return s.String()
}

func (s *ListProjectsRequestAliyunResourceTags) GetKey() *string {
	return s.Key
}

func (s *ListProjectsRequestAliyunResourceTags) GetValue() *string {
	return s.Value
}

func (s *ListProjectsRequestAliyunResourceTags) SetKey(v string) *ListProjectsRequestAliyunResourceTags {
	s.Key = &v
	return s
}

func (s *ListProjectsRequestAliyunResourceTags) SetValue(v string) *ListProjectsRequestAliyunResourceTags {
	s.Value = &v
	return s
}

func (s *ListProjectsRequestAliyunResourceTags) Validate() error {
	return dara.Validate(s)
}
