// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListInstanceCatalogRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAllType(v bool) *ListInstanceCatalogRequest
	GetAllType() *bool
	SetLang(v string) *ListInstanceCatalogRequest
	GetLang() *string
	SetOnlyCustom(v bool) *ListInstanceCatalogRequest
	GetOnlyCustom() *bool
	SetRegionId(v string) *ListInstanceCatalogRequest
	GetRegionId() *string
	SetRequirementIds(v []*int64) *ListInstanceCatalogRequest
	GetRequirementIds() []*int64
	SetResourceDirectoryAccountId(v int64) *ListInstanceCatalogRequest
	GetResourceDirectoryAccountId() *int64
	SetStandardIds(v []*int64) *ListInstanceCatalogRequest
	GetStandardIds() []*int64
	SetTaskSources(v []*string) *ListInstanceCatalogRequest
	GetTaskSources() []*string
	SetTypes(v []*string) *ListInstanceCatalogRequest
	GetTypes() []*string
}

type ListInstanceCatalogRequest struct {
	// Specifies whether to skip filtering the currently effective predefined asset scope. Valid values:
	//
	// - **true**: Skips filtering.
	//
	// - **false**: Filters the scope. This is the default value.
	//
	// example:
	//
	// true
	AllType *bool `json:"AllType,omitempty" xml:"AllType,omitempty"`
	// The language of the request and response messages. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// Specifies whether to filter assets that support custom checks. Valid values:
	//
	// - **true**: Filters assets that support custom checks.
	//
	// - **false**: Includes all checked assets. This is the default value.
	//
	// example:
	//
	// true
	OnlyCustom *bool `json:"OnlyCustom,omitempty" xml:"OnlyCustom,omitempty"`
	// The region ID of the instance to query. Valid values:
	//
	// - **cn-hangzhou**: Center
	//
	// - **ap-southeast-1**: Singapore
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The IDs of the requirements.
	RequirementIds []*int64 `json:"RequirementIds,omitempty" xml:"RequirementIds,omitempty" type:"Repeated"`
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The IDs of the standards.
	StandardIds []*int64 `json:"StandardIds,omitempty" xml:"StandardIds,omitempty" type:"Repeated"`
	// The sources of the tasks.
	TaskSources []*string `json:"TaskSources,omitempty" xml:"TaskSources,omitempty" type:"Repeated"`
	// The types of the check standards.
	Types []*string `json:"Types,omitempty" xml:"Types,omitempty" type:"Repeated"`
}

func (s ListInstanceCatalogRequest) String() string {
	return dara.Prettify(s)
}

func (s ListInstanceCatalogRequest) GoString() string {
	return s.String()
}

func (s *ListInstanceCatalogRequest) GetAllType() *bool {
	return s.AllType
}

func (s *ListInstanceCatalogRequest) GetLang() *string {
	return s.Lang
}

func (s *ListInstanceCatalogRequest) GetOnlyCustom() *bool {
	return s.OnlyCustom
}

func (s *ListInstanceCatalogRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ListInstanceCatalogRequest) GetRequirementIds() []*int64 {
	return s.RequirementIds
}

func (s *ListInstanceCatalogRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListInstanceCatalogRequest) GetStandardIds() []*int64 {
	return s.StandardIds
}

func (s *ListInstanceCatalogRequest) GetTaskSources() []*string {
	return s.TaskSources
}

func (s *ListInstanceCatalogRequest) GetTypes() []*string {
	return s.Types
}

func (s *ListInstanceCatalogRequest) SetAllType(v bool) *ListInstanceCatalogRequest {
	s.AllType = &v
	return s
}

func (s *ListInstanceCatalogRequest) SetLang(v string) *ListInstanceCatalogRequest {
	s.Lang = &v
	return s
}

func (s *ListInstanceCatalogRequest) SetOnlyCustom(v bool) *ListInstanceCatalogRequest {
	s.OnlyCustom = &v
	return s
}

func (s *ListInstanceCatalogRequest) SetRegionId(v string) *ListInstanceCatalogRequest {
	s.RegionId = &v
	return s
}

func (s *ListInstanceCatalogRequest) SetRequirementIds(v []*int64) *ListInstanceCatalogRequest {
	s.RequirementIds = v
	return s
}

func (s *ListInstanceCatalogRequest) SetResourceDirectoryAccountId(v int64) *ListInstanceCatalogRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListInstanceCatalogRequest) SetStandardIds(v []*int64) *ListInstanceCatalogRequest {
	s.StandardIds = v
	return s
}

func (s *ListInstanceCatalogRequest) SetTaskSources(v []*string) *ListInstanceCatalogRequest {
	s.TaskSources = v
	return s
}

func (s *ListInstanceCatalogRequest) SetTypes(v []*string) *ListInstanceCatalogRequest {
	s.Types = v
	return s
}

func (s *ListInstanceCatalogRequest) Validate() error {
	return dara.Validate(s)
}
