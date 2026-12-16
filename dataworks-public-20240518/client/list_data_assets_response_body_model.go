// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDataAssetsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPagingInfo(v *ListDataAssetsResponseBodyPagingInfo) *ListDataAssetsResponseBody
	GetPagingInfo() *ListDataAssetsResponseBodyPagingInfo
	SetRequestId(v string) *ListDataAssetsResponseBody
	GetRequestId() *string
}

type ListDataAssetsResponseBody struct {
	// The pagination information.
	PagingInfo *ListDataAssetsResponseBodyPagingInfo `json:"PagingInfo,omitempty" xml:"PagingInfo,omitempty" type:"Struct"`
	// Id of the request
	//
	// example:
	//
	// 0bc1ec92159376
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListDataAssetsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListDataAssetsResponseBody) GoString() string {
	return s.String()
}

func (s *ListDataAssetsResponseBody) GetPagingInfo() *ListDataAssetsResponseBodyPagingInfo {
	return s.PagingInfo
}

func (s *ListDataAssetsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListDataAssetsResponseBody) SetPagingInfo(v *ListDataAssetsResponseBodyPagingInfo) *ListDataAssetsResponseBody {
	s.PagingInfo = v
	return s
}

func (s *ListDataAssetsResponseBody) SetRequestId(v string) *ListDataAssetsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListDataAssetsResponseBody) Validate() error {
	if s.PagingInfo != nil {
		if err := s.PagingInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListDataAssetsResponseBodyPagingInfo struct {
	// The list of data assets.
	DataAssets []*ListDataAssetsResponseBodyPagingInfoDataAssets `json:"DataAssets,omitempty" xml:"DataAssets,omitempty" type:"Repeated"`
	// The page number.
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
	// The total number of entries.
	//
	// example:
	//
	// 100
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListDataAssetsResponseBodyPagingInfo) String() string {
	return dara.Prettify(s)
}

func (s ListDataAssetsResponseBodyPagingInfo) GoString() string {
	return s.String()
}

func (s *ListDataAssetsResponseBodyPagingInfo) GetDataAssets() []*ListDataAssetsResponseBodyPagingInfoDataAssets {
	return s.DataAssets
}

func (s *ListDataAssetsResponseBodyPagingInfo) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListDataAssetsResponseBodyPagingInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListDataAssetsResponseBodyPagingInfo) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListDataAssetsResponseBodyPagingInfo) SetDataAssets(v []*ListDataAssetsResponseBodyPagingInfoDataAssets) *ListDataAssetsResponseBodyPagingInfo {
	s.DataAssets = v
	return s
}

func (s *ListDataAssetsResponseBodyPagingInfo) SetPageNumber(v int32) *ListDataAssetsResponseBodyPagingInfo {
	s.PageNumber = &v
	return s
}

func (s *ListDataAssetsResponseBodyPagingInfo) SetPageSize(v int32) *ListDataAssetsResponseBodyPagingInfo {
	s.PageSize = &v
	return s
}

func (s *ListDataAssetsResponseBodyPagingInfo) SetTotalCount(v int32) *ListDataAssetsResponseBodyPagingInfo {
	s.TotalCount = &v
	return s
}

func (s *ListDataAssetsResponseBodyPagingInfo) Validate() error {
	if s.DataAssets != nil {
		for _, item := range s.DataAssets {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListDataAssetsResponseBodyPagingInfoDataAssets struct {
	// The asset category information.
	AssetCategories []*ListDataAssetsResponseBodyPagingInfoDataAssetsAssetCategories `json:"AssetCategories,omitempty" xml:"AssetCategories,omitempty" type:"Repeated"`
	// The list of tags associated with the data asset.
	DataAssetTagMappings []*ListDataAssetsResponseBodyPagingInfoDataAssetsDataAssetTagMappings `json:"DataAssetTagMappings,omitempty" xml:"DataAssetTagMappings,omitempty" type:"Repeated"`
	// The workspace environment to which the data asset belongs. Valid values:
	//
	// - Dev: Development environment.
	//
	// - Prod: Production environment.
	//
	// example:
	//
	// Prod
	EnvType *string `json:"EnvType,omitempty" xml:"EnvType,omitempty"`
	// The ID of the data asset.
	//
	// example:
	//
	// 7259557313
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The name of the data asset.
	//
	// example:
	//
	// ali_cn_es_gfn
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the DataWorks workspace.
	//
	// example:
	//
	// 54275
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The data asset type.
	//
	// - DataWorks table (`ACS::DataWorks::Table`)
	//
	// - DataWorks scheduled task (`ACS::DataWorks::Task`)
	//
	// example:
	//
	// ACS::DataWorks::Task
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListDataAssetsResponseBodyPagingInfoDataAssets) String() string {
	return dara.Prettify(s)
}

func (s ListDataAssetsResponseBodyPagingInfoDataAssets) GoString() string {
	return s.String()
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssets) GetAssetCategories() []*ListDataAssetsResponseBodyPagingInfoDataAssetsAssetCategories {
	return s.AssetCategories
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssets) GetDataAssetTagMappings() []*ListDataAssetsResponseBodyPagingInfoDataAssetsDataAssetTagMappings {
	return s.DataAssetTagMappings
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssets) GetEnvType() *string {
	return s.EnvType
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssets) GetId() *string {
	return s.Id
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssets) GetName() *string {
	return s.Name
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssets) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssets) GetType() *string {
	return s.Type
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssets) SetAssetCategories(v []*ListDataAssetsResponseBodyPagingInfoDataAssetsAssetCategories) *ListDataAssetsResponseBodyPagingInfoDataAssets {
	s.AssetCategories = v
	return s
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssets) SetDataAssetTagMappings(v []*ListDataAssetsResponseBodyPagingInfoDataAssetsDataAssetTagMappings) *ListDataAssetsResponseBodyPagingInfoDataAssets {
	s.DataAssetTagMappings = v
	return s
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssets) SetEnvType(v string) *ListDataAssetsResponseBodyPagingInfoDataAssets {
	s.EnvType = &v
	return s
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssets) SetId(v string) *ListDataAssetsResponseBodyPagingInfoDataAssets {
	s.Id = &v
	return s
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssets) SetName(v string) *ListDataAssetsResponseBodyPagingInfoDataAssets {
	s.Name = &v
	return s
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssets) SetProjectId(v int64) *ListDataAssetsResponseBodyPagingInfoDataAssets {
	s.ProjectId = &v
	return s
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssets) SetType(v string) *ListDataAssetsResponseBodyPagingInfoDataAssets {
	s.Type = &v
	return s
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssets) Validate() error {
	if s.AssetCategories != nil {
		for _, item := range s.AssetCategories {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.DataAssetTagMappings != nil {
		for _, item := range s.DataAssetTagMappings {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListDataAssetsResponseBodyPagingInfoDataAssetsAssetCategories struct {
	// The ID of the asset domain.
	//
	// example:
	//
	// 1001
	AssetDomainId *string `json:"AssetDomainId,omitempty" xml:"AssetDomainId,omitempty"`
	// The ID of the asset category.
	//
	// example:
	//
	// cate-xxxxxx
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The name of the asset category.
	//
	// example:
	//
	// Asset domain name
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s ListDataAssetsResponseBodyPagingInfoDataAssetsAssetCategories) String() string {
	return dara.Prettify(s)
}

func (s ListDataAssetsResponseBodyPagingInfoDataAssetsAssetCategories) GoString() string {
	return s.String()
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssetsAssetCategories) GetAssetDomainId() *string {
	return s.AssetDomainId
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssetsAssetCategories) GetId() *string {
	return s.Id
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssetsAssetCategories) GetName() *string {
	return s.Name
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssetsAssetCategories) SetAssetDomainId(v string) *ListDataAssetsResponseBodyPagingInfoDataAssetsAssetCategories {
	s.AssetDomainId = &v
	return s
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssetsAssetCategories) SetId(v string) *ListDataAssetsResponseBodyPagingInfoDataAssetsAssetCategories {
	s.Id = &v
	return s
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssetsAssetCategories) SetName(v string) *ListDataAssetsResponseBodyPagingInfoDataAssetsAssetCategories {
	s.Name = &v
	return s
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssetsAssetCategories) Validate() error {
	return dara.Validate(s)
}

type ListDataAssetsResponseBodyPagingInfoDataAssetsDataAssetTagMappings struct {
	// Specifies whether automatic lineage backtracking is enabled.
	//
	// example:
	//
	// false
	AutoTraceEnabled *bool `json:"AutoTraceEnabled,omitempty" xml:"AutoTraceEnabled,omitempty"`
	// The creator of the mapping relationship between the data asset and the tag.
	//
	// example:
	//
	// 12345
	Creator *string `json:"Creator,omitempty" xml:"Creator,omitempty"`
	// The ID of the data asset.
	//
	// example:
	//
	// 7259557313
	DataAssetId *string `json:"DataAssetId,omitempty" xml:"DataAssetId,omitempty"`
	// The tag key.
	//
	// example:
	//
	// key
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The source of the relationship between the data asset and the tag. Valid values:
	//
	// - System: The relationship is generated by operations in the data asset governance system.
	//
	// - UserDefined: The relationship is manually created by the user.
	//
	// example:
	//
	// UserDefined
	TagSource *string `json:"TagSource,omitempty" xml:"TagSource,omitempty"`
	// The tag value.
	//
	// example:
	//
	// value
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListDataAssetsResponseBodyPagingInfoDataAssetsDataAssetTagMappings) String() string {
	return dara.Prettify(s)
}

func (s ListDataAssetsResponseBodyPagingInfoDataAssetsDataAssetTagMappings) GoString() string {
	return s.String()
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssetsDataAssetTagMappings) GetAutoTraceEnabled() *bool {
	return s.AutoTraceEnabled
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssetsDataAssetTagMappings) GetCreator() *string {
	return s.Creator
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssetsDataAssetTagMappings) GetDataAssetId() *string {
	return s.DataAssetId
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssetsDataAssetTagMappings) GetKey() *string {
	return s.Key
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssetsDataAssetTagMappings) GetTagSource() *string {
	return s.TagSource
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssetsDataAssetTagMappings) GetValue() *string {
	return s.Value
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssetsDataAssetTagMappings) SetAutoTraceEnabled(v bool) *ListDataAssetsResponseBodyPagingInfoDataAssetsDataAssetTagMappings {
	s.AutoTraceEnabled = &v
	return s
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssetsDataAssetTagMappings) SetCreator(v string) *ListDataAssetsResponseBodyPagingInfoDataAssetsDataAssetTagMappings {
	s.Creator = &v
	return s
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssetsDataAssetTagMappings) SetDataAssetId(v string) *ListDataAssetsResponseBodyPagingInfoDataAssetsDataAssetTagMappings {
	s.DataAssetId = &v
	return s
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssetsDataAssetTagMappings) SetKey(v string) *ListDataAssetsResponseBodyPagingInfoDataAssetsDataAssetTagMappings {
	s.Key = &v
	return s
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssetsDataAssetTagMappings) SetTagSource(v string) *ListDataAssetsResponseBodyPagingInfoDataAssetsDataAssetTagMappings {
	s.TagSource = &v
	return s
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssetsDataAssetTagMappings) SetValue(v string) *ListDataAssetsResponseBodyPagingInfoDataAssetsDataAssetTagMappings {
	s.Value = &v
	return s
}

func (s *ListDataAssetsResponseBodyPagingInfoDataAssetsDataAssetTagMappings) Validate() error {
	return dara.Validate(s)
}
