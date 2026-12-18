// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iConfigureSynchronizationJobReplicatorCompareRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountId(v string) *ConfigureSynchronizationJobReplicatorCompareRequest
	GetAccountId() *string
	SetClientToken(v string) *ConfigureSynchronizationJobReplicatorCompareRequest
	GetClientToken() *string
	SetOwnerId(v string) *ConfigureSynchronizationJobReplicatorCompareRequest
	GetOwnerId() *string
	SetRegionId(v string) *ConfigureSynchronizationJobReplicatorCompareRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *ConfigureSynchronizationJobReplicatorCompareRequest
	GetResourceGroupId() *string
	SetSynchronizationDirection(v string) *ConfigureSynchronizationJobReplicatorCompareRequest
	GetSynchronizationDirection() *string
	SetSynchronizationJobId(v string) *ConfigureSynchronizationJobReplicatorCompareRequest
	GetSynchronizationJobId() *string
	SetSynchronizationReplicatorCompareEnable(v bool) *ConfigureSynchronizationJobReplicatorCompareRequest
	GetSynchronizationReplicatorCompareEnable() *bool
}

type ConfigureSynchronizationJobReplicatorCompareRequest struct {
	// The ID of the Alibaba Cloud account. You do not need to specify this parameter because it will soon be deprecated.
	//
	// example:
	//
	// 12323344****
	AccountId *string `json:"AccountId,omitempty" xml:"AccountId,omitempty"`
	// Ensures the idempotence of the request. You can generate the value from your client and make sure that the value is unique across different requests. The **ClientToken*	- value can contain only ASCII characters and cannot exceed 64 characters in length.
	//
	// example:
	//
	// 0c593ea1-3bea-11e9-b96b-88e9fe63****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	OwnerId     *string `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The region ID. Specify this parameter to indicate the region where the instance resides. For more information, see [Supported regions](https://help.aliyun.com/document_detail/141033.html).
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-acfmzawhxxc****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The synchronization direction. Valid values:
	//
	// - **Forward**: Forward.
	//
	// - **Reverse**: Reverse.
	//
	// > - Default value: **Forward**.
	//
	// - This parameter is required only when the synchronization topology of the data synchronization instance is two-way synchronization.
	//
	// example:
	//
	// Forward
	SynchronizationDirection *string `json:"SynchronizationDirection,omitempty" xml:"SynchronizationDirection,omitempty"`
	// Instance ID of the data synchronization instance. You can query instance ID by calling the [DescribeSynchronizationJobs](https://help.aliyun.com/document_detail/49454.html) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// dtsexjk1alb116****
	SynchronizationJobId *string `json:"SynchronizationJobId,omitempty" xml:"SynchronizationJobId,omitempty"`
	// The full-image matching switch. Valid values:
	//
	// - **true**: Enabled.
	//
	// - **false**: Disabled.
	//
	// example:
	//
	// true
	SynchronizationReplicatorCompareEnable *bool `json:"SynchronizationReplicatorCompareEnable,omitempty" xml:"SynchronizationReplicatorCompareEnable,omitempty"`
}

func (s ConfigureSynchronizationJobReplicatorCompareRequest) String() string {
	return dara.Prettify(s)
}

func (s ConfigureSynchronizationJobReplicatorCompareRequest) GoString() string {
	return s.String()
}

func (s *ConfigureSynchronizationJobReplicatorCompareRequest) GetAccountId() *string {
	return s.AccountId
}

func (s *ConfigureSynchronizationJobReplicatorCompareRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ConfigureSynchronizationJobReplicatorCompareRequest) GetOwnerId() *string {
	return s.OwnerId
}

func (s *ConfigureSynchronizationJobReplicatorCompareRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ConfigureSynchronizationJobReplicatorCompareRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ConfigureSynchronizationJobReplicatorCompareRequest) GetSynchronizationDirection() *string {
	return s.SynchronizationDirection
}

func (s *ConfigureSynchronizationJobReplicatorCompareRequest) GetSynchronizationJobId() *string {
	return s.SynchronizationJobId
}

func (s *ConfigureSynchronizationJobReplicatorCompareRequest) GetSynchronizationReplicatorCompareEnable() *bool {
	return s.SynchronizationReplicatorCompareEnable
}

func (s *ConfigureSynchronizationJobReplicatorCompareRequest) SetAccountId(v string) *ConfigureSynchronizationJobReplicatorCompareRequest {
	s.AccountId = &v
	return s
}

func (s *ConfigureSynchronizationJobReplicatorCompareRequest) SetClientToken(v string) *ConfigureSynchronizationJobReplicatorCompareRequest {
	s.ClientToken = &v
	return s
}

func (s *ConfigureSynchronizationJobReplicatorCompareRequest) SetOwnerId(v string) *ConfigureSynchronizationJobReplicatorCompareRequest {
	s.OwnerId = &v
	return s
}

func (s *ConfigureSynchronizationJobReplicatorCompareRequest) SetRegionId(v string) *ConfigureSynchronizationJobReplicatorCompareRequest {
	s.RegionId = &v
	return s
}

func (s *ConfigureSynchronizationJobReplicatorCompareRequest) SetResourceGroupId(v string) *ConfigureSynchronizationJobReplicatorCompareRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ConfigureSynchronizationJobReplicatorCompareRequest) SetSynchronizationDirection(v string) *ConfigureSynchronizationJobReplicatorCompareRequest {
	s.SynchronizationDirection = &v
	return s
}

func (s *ConfigureSynchronizationJobReplicatorCompareRequest) SetSynchronizationJobId(v string) *ConfigureSynchronizationJobReplicatorCompareRequest {
	s.SynchronizationJobId = &v
	return s
}

func (s *ConfigureSynchronizationJobReplicatorCompareRequest) SetSynchronizationReplicatorCompareEnable(v bool) *ConfigureSynchronizationJobReplicatorCompareRequest {
	s.SynchronizationReplicatorCompareEnable = &v
	return s
}

func (s *ConfigureSynchronizationJobReplicatorCompareRequest) Validate() error {
	return dara.Validate(s)
}
