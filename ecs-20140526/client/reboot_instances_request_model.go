// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRebootInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBatchOptimization(v string) *RebootInstancesRequest
	GetBatchOptimization() *string
	SetDryRun(v bool) *RebootInstancesRequest
	GetDryRun() *bool
	SetForceReboot(v bool) *RebootInstancesRequest
	GetForceReboot() *bool
	SetInstanceId(v []*string) *RebootInstancesRequest
	GetInstanceId() []*string
	SetOwnerAccount(v string) *RebootInstancesRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *RebootInstancesRequest
	GetOwnerId() *int64
	SetRegionId(v string) *RebootInstancesRequest
	GetRegionId() *string
	SetResourceOwnerAccount(v string) *RebootInstancesRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *RebootInstancesRequest
	GetResourceOwnerId() *int64
}

type RebootInstancesRequest struct {
	// Specifies the batch operation mode. Valid values:
	//
	// - AllTogether: In this mode, if all instances are restarted successfully, a success message is returned. If any instance fails the verification, all instances fail to restart, and a failure message is returned.
	//
	// - SuccessFirst: In this mode, each instance is restarted separately, and the returned result includes the operation result of each instance.
	//
	// Default value: AllTogether.
	//
	// example:
	//
	// AllTogether
	BatchOptimization *string `json:"BatchOptimization,omitempty" xml:"BatchOptimization,omitempty"`
	// Specifies whether to only precheck this request. Valid values:
	//
	// - true: sends a check request and does not restart the instance. Check items include whether required parameters are specified, the request format, and the instance status. If the check fails, the corresponding error is returned. If the check succeeds, DRYRUN.SUCCESS is returned.
	//
	// > If the BatchOptimization parameter is set to SuccessFirst, the precheck result for DryRun=true only returns DRYRUN.SUCCESS.
	//
	// - false: sends a normal request and directly restarts the instance after the check succeeds.
	//
	// Default value: false.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// Specifies whether to force a restart. Valid values:
	//
	// - true: forces a restart. This is equivalent to a typical power-off operation. All cached data that is not written to the storage device is lost.
	//
	// - false: performs a normal restart.
	//
	// Default value: false.
	//
	// example:
	//
	// false
	ForceReboot *bool `json:"ForceReboot,omitempty" xml:"ForceReboot,omitempty"`
	// The array of instance IDs. Array length: 1 to 100.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["i-bp67acfmxazb4p****"]
	InstanceId   []*string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty" type:"Repeated"`
	OwnerAccount *string   `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId      *int64    `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The region ID of the instance. You can call [DescribeRegions](https://help.aliyun.com/document_detail/25609.html) to view the latest list of Alibaba Cloud regions.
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

func (s RebootInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s RebootInstancesRequest) GoString() string {
	return s.String()
}

func (s *RebootInstancesRequest) GetBatchOptimization() *string {
	return s.BatchOptimization
}

func (s *RebootInstancesRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *RebootInstancesRequest) GetForceReboot() *bool {
	return s.ForceReboot
}

func (s *RebootInstancesRequest) GetInstanceId() []*string {
	return s.InstanceId
}

func (s *RebootInstancesRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *RebootInstancesRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *RebootInstancesRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *RebootInstancesRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *RebootInstancesRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *RebootInstancesRequest) SetBatchOptimization(v string) *RebootInstancesRequest {
	s.BatchOptimization = &v
	return s
}

func (s *RebootInstancesRequest) SetDryRun(v bool) *RebootInstancesRequest {
	s.DryRun = &v
	return s
}

func (s *RebootInstancesRequest) SetForceReboot(v bool) *RebootInstancesRequest {
	s.ForceReboot = &v
	return s
}

func (s *RebootInstancesRequest) SetInstanceId(v []*string) *RebootInstancesRequest {
	s.InstanceId = v
	return s
}

func (s *RebootInstancesRequest) SetOwnerAccount(v string) *RebootInstancesRequest {
	s.OwnerAccount = &v
	return s
}

func (s *RebootInstancesRequest) SetOwnerId(v int64) *RebootInstancesRequest {
	s.OwnerId = &v
	return s
}

func (s *RebootInstancesRequest) SetRegionId(v string) *RebootInstancesRequest {
	s.RegionId = &v
	return s
}

func (s *RebootInstancesRequest) SetResourceOwnerAccount(v string) *RebootInstancesRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *RebootInstancesRequest) SetResourceOwnerId(v int64) *RebootInstancesRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *RebootInstancesRequest) Validate() error {
	return dara.Validate(s)
}
