// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDBClusterShardNumberRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *ModifyDBClusterShardNumberRequest
	GetDBClusterId() *string
	SetDryRun(v bool) *ModifyDBClusterShardNumberRequest
	GetDryRun() *bool
	SetIsRollback(v bool) *ModifyDBClusterShardNumberRequest
	GetIsRollback() *bool
	SetNewShardNumber(v int64) *ModifyDBClusterShardNumberRequest
	GetNewShardNumber() *int64
	SetOwnerAccount(v string) *ModifyDBClusterShardNumberRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *ModifyDBClusterShardNumberRequest
	GetOwnerId() *int64
	SetRegionId(v string) *ModifyDBClusterShardNumberRequest
	GetRegionId() *string
	SetResourceOwnerAccount(v string) *ModifyDBClusterShardNumberRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *ModifyDBClusterShardNumberRequest
	GetResourceOwnerId() *int64
	SetSwitchTime(v string) *ModifyDBClusterShardNumberRequest
	GetSwitchTime() *string
	SetSwitchTimeMode(v int64) *ModifyDBClusterShardNumberRequest
	GetSwitchTimeMode() *int64
}

type ModifyDBClusterShardNumberRequest struct {
	// The ID of the AnalyticDB for MySQL Data Warehouse Edition cluster.
	//
	// > You can call the [DescribeDBClusters](https://help.aliyun.com/document_detail/129857.html) operation to query the IDs of all AnalyticDB for MySQL Data Warehouse Edition clusters in the specified region.
	//
	// This parameter is required.
	//
	// example:
	//
	// amv-bp1xxxxxxxx47
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// Specifies whether to only precheck the request. Default value: false. Valid values:
	//
	// - true: Sends a check request to verify whether the instance meets the prerequisites for modifying the number of shards and whether the specified target number of shards is valid. The modification is **not*	- executed.
	//
	// - false (default): Sends a normal request. After the request passes the check, a background task is triggered to change the number of shards for the cluster.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// Specifies whether to roll back the operation.
	IsRollback *bool `json:"IsRollback,omitempty" xml:"IsRollback,omitempty"`
	// The target number of shards.
	//
	// example:
	//
	// 256
	NewShardNumber *int64  `json:"NewShardNumber,omitempty" xml:"NewShardNumber,omitempty"`
	OwnerAccount   *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId        *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The region ID.
	//
	// > You can call the [DescribeRegions](https://help.aliyun.com/document_detail/143074.html) operation to query region IDs.
	//
	// example:
	//
	// cn-hangzhou
	RegionId             *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The time when the system executes the operation for the target pending O&M event. Specify the time in the `yyyy-MM-ddTHH:mm:ssZ` format. The time must be in UTC.
	//
	// example:
	//
	// 2021-07-09T22:00:00Z
	SwitchTime *string `json:"SwitchTime,omitempty" xml:"SwitchTime,omitempty"`
	// The execution time of the modification. Valid values:
	//
	// - **0**: Default value. The modification is executed immediately.
	//
	// - **1**: The modification is executed within the O&M window of the instance.
	//
	// - **2**: The modification is executed at a specified time. If you set this parameter to 2, you must also specify the **SwitchTime*	- parameter.
	//
	// example:
	//
	// 0
	SwitchTimeMode *int64 `json:"SwitchTimeMode,omitempty" xml:"SwitchTimeMode,omitempty"`
}

func (s ModifyDBClusterShardNumberRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyDBClusterShardNumberRequest) GoString() string {
	return s.String()
}

func (s *ModifyDBClusterShardNumberRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *ModifyDBClusterShardNumberRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *ModifyDBClusterShardNumberRequest) GetIsRollback() *bool {
	return s.IsRollback
}

func (s *ModifyDBClusterShardNumberRequest) GetNewShardNumber() *int64 {
	return s.NewShardNumber
}

func (s *ModifyDBClusterShardNumberRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *ModifyDBClusterShardNumberRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *ModifyDBClusterShardNumberRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyDBClusterShardNumberRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *ModifyDBClusterShardNumberRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *ModifyDBClusterShardNumberRequest) GetSwitchTime() *string {
	return s.SwitchTime
}

func (s *ModifyDBClusterShardNumberRequest) GetSwitchTimeMode() *int64 {
	return s.SwitchTimeMode
}

func (s *ModifyDBClusterShardNumberRequest) SetDBClusterId(v string) *ModifyDBClusterShardNumberRequest {
	s.DBClusterId = &v
	return s
}

func (s *ModifyDBClusterShardNumberRequest) SetDryRun(v bool) *ModifyDBClusterShardNumberRequest {
	s.DryRun = &v
	return s
}

func (s *ModifyDBClusterShardNumberRequest) SetIsRollback(v bool) *ModifyDBClusterShardNumberRequest {
	s.IsRollback = &v
	return s
}

func (s *ModifyDBClusterShardNumberRequest) SetNewShardNumber(v int64) *ModifyDBClusterShardNumberRequest {
	s.NewShardNumber = &v
	return s
}

func (s *ModifyDBClusterShardNumberRequest) SetOwnerAccount(v string) *ModifyDBClusterShardNumberRequest {
	s.OwnerAccount = &v
	return s
}

func (s *ModifyDBClusterShardNumberRequest) SetOwnerId(v int64) *ModifyDBClusterShardNumberRequest {
	s.OwnerId = &v
	return s
}

func (s *ModifyDBClusterShardNumberRequest) SetRegionId(v string) *ModifyDBClusterShardNumberRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyDBClusterShardNumberRequest) SetResourceOwnerAccount(v string) *ModifyDBClusterShardNumberRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *ModifyDBClusterShardNumberRequest) SetResourceOwnerId(v int64) *ModifyDBClusterShardNumberRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *ModifyDBClusterShardNumberRequest) SetSwitchTime(v string) *ModifyDBClusterShardNumberRequest {
	s.SwitchTime = &v
	return s
}

func (s *ModifyDBClusterShardNumberRequest) SetSwitchTimeMode(v int64) *ModifyDBClusterShardNumberRequest {
	s.SwitchTimeMode = &v
	return s
}

func (s *ModifyDBClusterShardNumberRequest) Validate() error {
	return dara.Validate(s)
}
