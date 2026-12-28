// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iIgnoreCheckItemsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCheckAndRiskTypeList(v []*IgnoreCheckItemsRequestCheckAndRiskTypeList) *IgnoreCheckItemsRequest
	GetCheckAndRiskTypeList() []*IgnoreCheckItemsRequestCheckAndRiskTypeList
	SetCheckIds(v []*int64) *IgnoreCheckItemsRequest
	GetCheckIds() []*int64
	SetContainerItems(v []*IgnoreCheckItemsRequestContainerItems) *IgnoreCheckItemsRequest
	GetContainerItems() []*IgnoreCheckItemsRequestContainerItems
	SetLang(v string) *IgnoreCheckItemsRequest
	GetLang() *string
	SetReason(v string) *IgnoreCheckItemsRequest
	GetReason() *string
	SetResourceDirectoryAccountId(v int64) *IgnoreCheckItemsRequest
	GetResourceDirectoryAccountId() *int64
	SetSource(v string) *IgnoreCheckItemsRequest
	GetSource() *string
	SetType(v int32) *IgnoreCheckItemsRequest
	GetType() *int32
	SetUuidList(v []*string) *IgnoreCheckItemsRequest
	GetUuidList() []*string
}

type IgnoreCheckItemsRequest struct {
	// The list of check items to ignore. You must specify at least one of CheckIds and CheckAndRiskTypeList. If neither is specified, the service returns HcIllegalParameter (HTTP 400).
	CheckAndRiskTypeList []*IgnoreCheckItemsRequestCheckAndRiskTypeList `json:"CheckAndRiskTypeList,omitempty" xml:"CheckAndRiskTypeList,omitempty" type:"Repeated"`
	// The list of check item IDs. You must specify at least one of CheckIds and CheckAndRiskTypeList. If neither is specified, the service returns HcIllegalParameter (HTTP 400).
	CheckIds []*int64 `json:"CheckIds,omitempty" xml:"CheckIds,omitempty" type:"Repeated"`
	// The list of names of the containers to add to the whitelist.
	ContainerItems []*IgnoreCheckItemsRequestContainerItems `json:"ContainerItems,omitempty" xml:"ContainerItems,omitempty" type:"Repeated"`
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The reason for whitelisting.
	//
	// example:
	//
	// already config in another way
	Reason *string `json:"Reason,omitempty" xml:"Reason,omitempty"`
	// The ID of the member accounts in the resource folder. The ID is an Alibaba Cloud account ID. You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The data source. Valid values:
	//
	// - **default**: Host baseline.
	//
	// - **agentless**: Agentless baseline.
	//
	// example:
	//
	// agentless
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The operation type. Valid values:
	//
	// - **1**: Ignore.
	//
	// - **2**: Cancel ignore.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Type *int32 `json:"Type,omitempty" xml:"Type,omitempty"`
	// The list of UUIDs of the servers to ignore. You can call the [DescribeCloudCenterInstances](https://help.aliyun.com/document_detail/141932.html) operation to obtain the UUIDs of the servers.
	UuidList []*string `json:"UuidList,omitempty" xml:"UuidList,omitempty" type:"Repeated"`
}

func (s IgnoreCheckItemsRequest) String() string {
	return dara.Prettify(s)
}

func (s IgnoreCheckItemsRequest) GoString() string {
	return s.String()
}

func (s *IgnoreCheckItemsRequest) GetCheckAndRiskTypeList() []*IgnoreCheckItemsRequestCheckAndRiskTypeList {
	return s.CheckAndRiskTypeList
}

func (s *IgnoreCheckItemsRequest) GetCheckIds() []*int64 {
	return s.CheckIds
}

func (s *IgnoreCheckItemsRequest) GetContainerItems() []*IgnoreCheckItemsRequestContainerItems {
	return s.ContainerItems
}

func (s *IgnoreCheckItemsRequest) GetLang() *string {
	return s.Lang
}

func (s *IgnoreCheckItemsRequest) GetReason() *string {
	return s.Reason
}

func (s *IgnoreCheckItemsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *IgnoreCheckItemsRequest) GetSource() *string {
	return s.Source
}

func (s *IgnoreCheckItemsRequest) GetType() *int32 {
	return s.Type
}

func (s *IgnoreCheckItemsRequest) GetUuidList() []*string {
	return s.UuidList
}

func (s *IgnoreCheckItemsRequest) SetCheckAndRiskTypeList(v []*IgnoreCheckItemsRequestCheckAndRiskTypeList) *IgnoreCheckItemsRequest {
	s.CheckAndRiskTypeList = v
	return s
}

func (s *IgnoreCheckItemsRequest) SetCheckIds(v []*int64) *IgnoreCheckItemsRequest {
	s.CheckIds = v
	return s
}

func (s *IgnoreCheckItemsRequest) SetContainerItems(v []*IgnoreCheckItemsRequestContainerItems) *IgnoreCheckItemsRequest {
	s.ContainerItems = v
	return s
}

func (s *IgnoreCheckItemsRequest) SetLang(v string) *IgnoreCheckItemsRequest {
	s.Lang = &v
	return s
}

func (s *IgnoreCheckItemsRequest) SetReason(v string) *IgnoreCheckItemsRequest {
	s.Reason = &v
	return s
}

func (s *IgnoreCheckItemsRequest) SetResourceDirectoryAccountId(v int64) *IgnoreCheckItemsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *IgnoreCheckItemsRequest) SetSource(v string) *IgnoreCheckItemsRequest {
	s.Source = &v
	return s
}

func (s *IgnoreCheckItemsRequest) SetType(v int32) *IgnoreCheckItemsRequest {
	s.Type = &v
	return s
}

func (s *IgnoreCheckItemsRequest) SetUuidList(v []*string) *IgnoreCheckItemsRequest {
	s.UuidList = v
	return s
}

func (s *IgnoreCheckItemsRequest) Validate() error {
	if s.CheckAndRiskTypeList != nil {
		for _, item := range s.CheckAndRiskTypeList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ContainerItems != nil {
		for _, item := range s.ContainerItems {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type IgnoreCheckItemsRequestCheckAndRiskTypeList struct {
	// The ID of the check item.
	//
	// example:
	//
	// 52
	CheckId *int64 `json:"CheckId,omitempty" xml:"CheckId,omitempty"`
	// The baseline risk type.
	//
	// example:
	//
	// weak_password
	RiskType *string `json:"RiskType,omitempty" xml:"RiskType,omitempty"`
}

func (s IgnoreCheckItemsRequestCheckAndRiskTypeList) String() string {
	return dara.Prettify(s)
}

func (s IgnoreCheckItemsRequestCheckAndRiskTypeList) GoString() string {
	return s.String()
}

func (s *IgnoreCheckItemsRequestCheckAndRiskTypeList) GetCheckId() *int64 {
	return s.CheckId
}

func (s *IgnoreCheckItemsRequestCheckAndRiskTypeList) GetRiskType() *string {
	return s.RiskType
}

func (s *IgnoreCheckItemsRequestCheckAndRiskTypeList) SetCheckId(v int64) *IgnoreCheckItemsRequestCheckAndRiskTypeList {
	s.CheckId = &v
	return s
}

func (s *IgnoreCheckItemsRequestCheckAndRiskTypeList) SetRiskType(v string) *IgnoreCheckItemsRequestCheckAndRiskTypeList {
	s.RiskType = &v
	return s
}

func (s *IgnoreCheckItemsRequestCheckAndRiskTypeList) Validate() error {
	return dara.Validate(s)
}

type IgnoreCheckItemsRequestContainerItems struct {
	// The names of the containers to add to the whitelist for the current asset, separated by commas.
	//
	// example:
	//
	// "anythingllm,ChuanhuChat"
	ContainerNames *string `json:"ContainerNames,omitempty" xml:"ContainerNames,omitempty"`
	// The UUID of the asset. You can call the [DescribeCloudCenterInstances](~~DescribeCloudCenterInstances~~) operation to obtain this parameter.
	//
	// example:
	//
	// 14eb2fb6-ab02-4869-a1e1-2cdb0f7*****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s IgnoreCheckItemsRequestContainerItems) String() string {
	return dara.Prettify(s)
}

func (s IgnoreCheckItemsRequestContainerItems) GoString() string {
	return s.String()
}

func (s *IgnoreCheckItemsRequestContainerItems) GetContainerNames() *string {
	return s.ContainerNames
}

func (s *IgnoreCheckItemsRequestContainerItems) GetUuid() *string {
	return s.Uuid
}

func (s *IgnoreCheckItemsRequestContainerItems) SetContainerNames(v string) *IgnoreCheckItemsRequestContainerItems {
	s.ContainerNames = &v
	return s
}

func (s *IgnoreCheckItemsRequestContainerItems) SetUuid(v string) *IgnoreCheckItemsRequestContainerItems {
	s.Uuid = &v
	return s
}

func (s *IgnoreCheckItemsRequestContainerItems) Validate() error {
	return dara.Validate(s)
}
