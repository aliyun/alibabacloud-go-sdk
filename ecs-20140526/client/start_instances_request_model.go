// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBatchOptimization(v string) *StartInstancesRequest
	GetBatchOptimization() *string
	SetDryRun(v bool) *StartInstancesRequest
	GetDryRun() *bool
	SetInstanceId(v []*string) *StartInstancesRequest
	GetInstanceId() []*string
	SetOwnerAccount(v string) *StartInstancesRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *StartInstancesRequest
	GetOwnerId() *int64
	SetRegionId(v string) *StartInstancesRequest
	GetRegionId() *string
	SetResourceOwnerAccount(v string) *StartInstancesRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *StartInstancesRequest
	GetResourceOwnerId() *int64
}

type StartInstancesRequest struct {
	// Specifies the batch operation mode. Valid values:
	//
	// - AllTogether: In this mode, if all instances are started, a success message is returned. If any instance fails the check, all instances fail to start, and a failure message is returned.
	//
	// - SuccessFirst: In this mode, each instance is started separately, and the response includes the operation result of each instance.
	//
	// Default value: AllTogether.
	//
	// example:
	//
	// AllTogether
	BatchOptimization *string `json:"BatchOptimization,omitempty" xml:"BatchOptimization,omitempty"`
	// Specifies whether to only precheck the request. Valid values:
	//
	// - true: sends a check request and does not start the instances. Check items include whether required parameters are specified, the request format, and the instance status. If the check fails, an error is returned. If the check succeeds, `DRYRUN.SUCCESS` is returned.
	//
	// > If the `BatchOptimization` parameter is set to `SuccessFirst`, the precheck result for `DryRun=true` only returns `DRYRUN.SUCCESS`.
	//
	// - false: sends a normal request and starts the instances directly after the check succeeds.
	//
	// Default value: false.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The instance IDs. Array length: 1 to 100.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["i-bp67acfmxazb4p****"]
	InstanceId   []*string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty" type:"Repeated"`
	OwnerAccount *string   `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId      *int64    `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The region ID of the instances. You can call [DescribeRegions](https://help.aliyun.com/document_detail/25609.html) to view the latest Alibaba Cloud region list.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId             *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
}

func (s StartInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s StartInstancesRequest) GoString() string {
	return s.String()
}

func (s *StartInstancesRequest) GetBatchOptimization() *string {
	return s.BatchOptimization
}

func (s *StartInstancesRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *StartInstancesRequest) GetInstanceId() []*string {
	return s.InstanceId
}

func (s *StartInstancesRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *StartInstancesRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *StartInstancesRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *StartInstancesRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *StartInstancesRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *StartInstancesRequest) SetBatchOptimization(v string) *StartInstancesRequest {
	s.BatchOptimization = &v
	return s
}

func (s *StartInstancesRequest) SetDryRun(v bool) *StartInstancesRequest {
	s.DryRun = &v
	return s
}

func (s *StartInstancesRequest) SetInstanceId(v []*string) *StartInstancesRequest {
	s.InstanceId = v
	return s
}

func (s *StartInstancesRequest) SetOwnerAccount(v string) *StartInstancesRequest {
	s.OwnerAccount = &v
	return s
}

func (s *StartInstancesRequest) SetOwnerId(v int64) *StartInstancesRequest {
	s.OwnerId = &v
	return s
}

func (s *StartInstancesRequest) SetRegionId(v string) *StartInstancesRequest {
	s.RegionId = &v
	return s
}

func (s *StartInstancesRequest) SetResourceOwnerAccount(v string) *StartInstancesRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *StartInstancesRequest) SetResourceOwnerId(v int64) *StartInstancesRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *StartInstancesRequest) Validate() error {
	return dara.Validate(s)
}
