// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iConfigSetListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetConfigSets(v []*ConfigSetListResponseBodyConfigSets) *ConfigSetListResponseBody
	GetConfigSets() []*ConfigSetListResponseBodyConfigSets
	SetCurrentPage(v int32) *ConfigSetListResponseBody
	GetCurrentPage() *int32
	SetHasMore(v bool) *ConfigSetListResponseBody
	GetHasMore() *bool
	SetPageSize(v int32) *ConfigSetListResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ConfigSetListResponseBody
	GetRequestId() *string
	SetTotalCounts(v int32) *ConfigSetListResponseBody
	GetTotalCounts() *int32
}

type ConfigSetListResponseBody struct {
	// The list of configuration sets.
	ConfigSets []*ConfigSetListResponseBodyConfigSets `json:"ConfigSets,omitempty" xml:"ConfigSets,omitempty" type:"Repeated"`
	// The current page number.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Indicates whether a next page exists.
	//
	// example:
	//
	// false
	HasMore *bool `json:"HasMore,omitempty" xml:"HasMore,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 019FE96C-7299-5447-AAEA-AC5629849EEF
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of entries that meet the request conditions.
	//
	// example:
	//
	// 5
	TotalCounts *int32 `json:"TotalCounts,omitempty" xml:"TotalCounts,omitempty"`
}

func (s ConfigSetListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ConfigSetListResponseBody) GoString() string {
	return s.String()
}

func (s *ConfigSetListResponseBody) GetConfigSets() []*ConfigSetListResponseBodyConfigSets {
	return s.ConfigSets
}

func (s *ConfigSetListResponseBody) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ConfigSetListResponseBody) GetHasMore() *bool {
	return s.HasMore
}

func (s *ConfigSetListResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ConfigSetListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ConfigSetListResponseBody) GetTotalCounts() *int32 {
	return s.TotalCounts
}

func (s *ConfigSetListResponseBody) SetConfigSets(v []*ConfigSetListResponseBodyConfigSets) *ConfigSetListResponseBody {
	s.ConfigSets = v
	return s
}

func (s *ConfigSetListResponseBody) SetCurrentPage(v int32) *ConfigSetListResponseBody {
	s.CurrentPage = &v
	return s
}

func (s *ConfigSetListResponseBody) SetHasMore(v bool) *ConfigSetListResponseBody {
	s.HasMore = &v
	return s
}

func (s *ConfigSetListResponseBody) SetPageSize(v int32) *ConfigSetListResponseBody {
	s.PageSize = &v
	return s
}

func (s *ConfigSetListResponseBody) SetRequestId(v string) *ConfigSetListResponseBody {
	s.RequestId = &v
	return s
}

func (s *ConfigSetListResponseBody) SetTotalCounts(v int32) *ConfigSetListResponseBody {
	s.TotalCounts = &v
	return s
}

func (s *ConfigSetListResponseBody) Validate() error {
	if s.ConfigSets != nil {
		for _, item := range s.ConfigSets {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ConfigSetListResponseBodyConfigSets struct {
	// The description.
	//
	// example:
	//
	// This is a sample configuration set
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The list of associated sender addresses.
	FromAddresses []*string `json:"FromAddresses,omitempty" xml:"FromAddresses,omitempty" type:"Repeated"`
	// The ID of the configuration set.
	//
	// example:
	//
	// a3xxxfee-f95e-459c-a15e-fd5xxxxxx1ba
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The IP pool.
	IpPool *ConfigSetListResponseBodyConfigSetsIpPool `json:"IpPool,omitempty" xml:"IpPool,omitempty" type:"Struct"`
	// Specifies whether to fall back to the public channel when an issue occurs with the associated dedicated IP pool.
	//
	// - true (fallback): During each delivery, the system excludes dedicated IPs that are throttled or blocklisted by the destination mailbox provider and prioritizes other available IPs in the pool. If all IPs in the pool are throttled or blocklisted by the provider, the system automatically switches to the public channel to ensure delivery success. The system automatically resumes using dedicated IPs after the throttling or blocklisting is lifted.
	//
	// - false (no fallback): The system uses only the associated dedicated IP pool. If IPs in the pool are throttled or blocklisted, the system continues to use them, which may cause delivery failures or delays but ensures that the sender IP is always your dedicated IP.
	//
	// example:
	//
	// true
	IsPublicChannelBackoff *bool `json:"IsPublicChannelBackoff,omitempty" xml:"IsPublicChannelBackoff,omitempty"`
	// The name of the configuration set.
	//
	// example:
	//
	// demo-config
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The address validation feature options.
	ValidationOption *ConfigSetListResponseBodyConfigSetsValidationOption `json:"ValidationOption,omitempty" xml:"ValidationOption,omitempty" type:"Struct"`
}

func (s ConfigSetListResponseBodyConfigSets) String() string {
	return dara.Prettify(s)
}

func (s ConfigSetListResponseBodyConfigSets) GoString() string {
	return s.String()
}

func (s *ConfigSetListResponseBodyConfigSets) GetDescription() *string {
	return s.Description
}

func (s *ConfigSetListResponseBodyConfigSets) GetFromAddresses() []*string {
	return s.FromAddresses
}

func (s *ConfigSetListResponseBodyConfigSets) GetId() *string {
	return s.Id
}

func (s *ConfigSetListResponseBodyConfigSets) GetIpPool() *ConfigSetListResponseBodyConfigSetsIpPool {
	return s.IpPool
}

func (s *ConfigSetListResponseBodyConfigSets) GetIsPublicChannelBackoff() *bool {
	return s.IsPublicChannelBackoff
}

func (s *ConfigSetListResponseBodyConfigSets) GetName() *string {
	return s.Name
}

func (s *ConfigSetListResponseBodyConfigSets) GetValidationOption() *ConfigSetListResponseBodyConfigSetsValidationOption {
	return s.ValidationOption
}

func (s *ConfigSetListResponseBodyConfigSets) SetDescription(v string) *ConfigSetListResponseBodyConfigSets {
	s.Description = &v
	return s
}

func (s *ConfigSetListResponseBodyConfigSets) SetFromAddresses(v []*string) *ConfigSetListResponseBodyConfigSets {
	s.FromAddresses = v
	return s
}

func (s *ConfigSetListResponseBodyConfigSets) SetId(v string) *ConfigSetListResponseBodyConfigSets {
	s.Id = &v
	return s
}

func (s *ConfigSetListResponseBodyConfigSets) SetIpPool(v *ConfigSetListResponseBodyConfigSetsIpPool) *ConfigSetListResponseBodyConfigSets {
	s.IpPool = v
	return s
}

func (s *ConfigSetListResponseBodyConfigSets) SetIsPublicChannelBackoff(v bool) *ConfigSetListResponseBodyConfigSets {
	s.IsPublicChannelBackoff = &v
	return s
}

func (s *ConfigSetListResponseBodyConfigSets) SetName(v string) *ConfigSetListResponseBodyConfigSets {
	s.Name = &v
	return s
}

func (s *ConfigSetListResponseBodyConfigSets) SetValidationOption(v *ConfigSetListResponseBodyConfigSetsValidationOption) *ConfigSetListResponseBodyConfigSets {
	s.ValidationOption = v
	return s
}

func (s *ConfigSetListResponseBodyConfigSets) Validate() error {
	if s.IpPool != nil {
		if err := s.IpPool.Validate(); err != nil {
			return err
		}
	}
	if s.ValidationOption != nil {
		if err := s.ValidationOption.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ConfigSetListResponseBodyConfigSetsIpPool struct {
	// The ID of the associated IP pool.
	//
	// example:
	//
	// 55xxxcff-ff22-4c00-854b-8997xxxxxx3a
	IpPoolId *string `json:"IpPoolId,omitempty" xml:"IpPoolId,omitempty"`
	// The name of the associated IP pool.
	//
	// example:
	//
	// demo-ip-pool
	IpPoolName *string `json:"IpPoolName,omitempty" xml:"IpPoolName,omitempty"`
}

func (s ConfigSetListResponseBodyConfigSetsIpPool) String() string {
	return dara.Prettify(s)
}

func (s ConfigSetListResponseBodyConfigSetsIpPool) GoString() string {
	return s.String()
}

func (s *ConfigSetListResponseBodyConfigSetsIpPool) GetIpPoolId() *string {
	return s.IpPoolId
}

func (s *ConfigSetListResponseBodyConfigSetsIpPool) GetIpPoolName() *string {
	return s.IpPoolName
}

func (s *ConfigSetListResponseBodyConfigSetsIpPool) SetIpPoolId(v string) *ConfigSetListResponseBodyConfigSetsIpPool {
	s.IpPoolId = &v
	return s
}

func (s *ConfigSetListResponseBodyConfigSetsIpPool) SetIpPoolName(v string) *ConfigSetListResponseBodyConfigSetsIpPool {
	s.IpPoolName = &v
	return s
}

func (s *ConfigSetListResponseBodyConfigSetsIpPool) Validate() error {
	return dara.Validate(s)
}

type ConfigSetListResponseBodyConfigSetsValidationOption struct {
	// Specifies whether the address validation feature is enabled.
	//
	// - true: Enabled. This corresponds to the BASIC_ONLY mode of the ValidateEmail operation.
	//
	// - false: Disabled.
	//
	// example:
	//
	// true
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// The list of primary recipient address validation statuses to block. Before sending, the system pre-validates the recipient address. Emails whose primary validation status matches a status in this list are rejected.
	ForbiddenStatusList []*string `json:"ForbiddenStatusList,omitempty" xml:"ForbiddenStatusList,omitempty" type:"Repeated"`
	// The list of secondary recipient address validation statuses to block. This provides finer-grained blocking control than primary statuses and takes effect as a union with ForbiddenStatusList. An email is blocked if its status matches any status in either list.
	ForbiddenSubStatusList []*string `json:"ForbiddenSubStatusList,omitempty" xml:"ForbiddenSubStatusList,omitempty" type:"Repeated"`
}

func (s ConfigSetListResponseBodyConfigSetsValidationOption) String() string {
	return dara.Prettify(s)
}

func (s ConfigSetListResponseBodyConfigSetsValidationOption) GoString() string {
	return s.String()
}

func (s *ConfigSetListResponseBodyConfigSetsValidationOption) GetEnabled() *bool {
	return s.Enabled
}

func (s *ConfigSetListResponseBodyConfigSetsValidationOption) GetForbiddenStatusList() []*string {
	return s.ForbiddenStatusList
}

func (s *ConfigSetListResponseBodyConfigSetsValidationOption) GetForbiddenSubStatusList() []*string {
	return s.ForbiddenSubStatusList
}

func (s *ConfigSetListResponseBodyConfigSetsValidationOption) SetEnabled(v bool) *ConfigSetListResponseBodyConfigSetsValidationOption {
	s.Enabled = &v
	return s
}

func (s *ConfigSetListResponseBodyConfigSetsValidationOption) SetForbiddenStatusList(v []*string) *ConfigSetListResponseBodyConfigSetsValidationOption {
	s.ForbiddenStatusList = v
	return s
}

func (s *ConfigSetListResponseBodyConfigSetsValidationOption) SetForbiddenSubStatusList(v []*string) *ConfigSetListResponseBodyConfigSetsValidationOption {
	s.ForbiddenSubStatusList = v
	return s
}

func (s *ConfigSetListResponseBodyConfigSetsValidationOption) Validate() error {
	return dara.Validate(s)
}
