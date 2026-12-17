// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInitSasPostPaidAsyncRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAutoBind(v int32) *InitSasPostPaidAsyncRequest
	GetAutoBind() *int32
	SetAutoCloseSwitch(v int32) *InitSasPostPaidAsyncRequest
	GetAutoCloseSwitch() *int32
	SetInstances(v []*InitSasPostPaidAsyncRequestInstances) *InitSasPostPaidAsyncRequest
	GetInstances() []*InitSasPostPaidAsyncRequestInstances
	SetIsTrial(v bool) *InitSasPostPaidAsyncRequest
	GetIsTrial() *bool
}

type InitSasPostPaidAsyncRequest struct {
	// The method for automatically binding protection to new assets. Valid values:
	//
	// - **0**: Do not bind.
	//
	// - **1**: Bind only for the free edition.
	//
	// - **2**: Bind for both free and paid editions.
	//
	// example:
	//
	// 1
	AutoBind *int32 `json:"AutoBind,omitempty" xml:"AutoBind,omitempty"`
	// Specifies whether to automatically disable the service when the trial plan expires. A value of 1 indicates that the feature is enabled. A value of 0 indicates that the feature is disabled. Default value: 1.
	//
	// example:
	//
	// 1
	AutoCloseSwitch *int32 `json:"AutoCloseSwitch,omitempty" xml:"AutoCloseSwitch,omitempty"`
	// The list of asset instances.
	Instances []*InitSasPostPaidAsyncRequestInstances `json:"Instances,omitempty" xml:"Instances,omitempty" type:"Repeated"`
	// Specifies whether to activate the service as a trial. Valid values:
	//
	// - **true**: Trial.
	//
	// - **false**: Official activation.
	IsTrial *bool `json:"IsTrial,omitempty" xml:"IsTrial,omitempty"`
}

func (s InitSasPostPaidAsyncRequest) String() string {
	return dara.Prettify(s)
}

func (s InitSasPostPaidAsyncRequest) GoString() string {
	return s.String()
}

func (s *InitSasPostPaidAsyncRequest) GetAutoBind() *int32 {
	return s.AutoBind
}

func (s *InitSasPostPaidAsyncRequest) GetAutoCloseSwitch() *int32 {
	return s.AutoCloseSwitch
}

func (s *InitSasPostPaidAsyncRequest) GetInstances() []*InitSasPostPaidAsyncRequestInstances {
	return s.Instances
}

func (s *InitSasPostPaidAsyncRequest) GetIsTrial() *bool {
	return s.IsTrial
}

func (s *InitSasPostPaidAsyncRequest) SetAutoBind(v int32) *InitSasPostPaidAsyncRequest {
	s.AutoBind = &v
	return s
}

func (s *InitSasPostPaidAsyncRequest) SetAutoCloseSwitch(v int32) *InitSasPostPaidAsyncRequest {
	s.AutoCloseSwitch = &v
	return s
}

func (s *InitSasPostPaidAsyncRequest) SetInstances(v []*InitSasPostPaidAsyncRequestInstances) *InitSasPostPaidAsyncRequest {
	s.Instances = v
	return s
}

func (s *InitSasPostPaidAsyncRequest) SetIsTrial(v bool) *InitSasPostPaidAsyncRequest {
	s.IsTrial = &v
	return s
}

func (s *InitSasPostPaidAsyncRequest) Validate() error {
	if s.Instances != nil {
		for _, item := range s.Instances {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type InitSasPostPaidAsyncRequestInstances struct {
	// The number of CPU cores of the asset.
	//
	// example:
	//
	// 4
	Cores *int32 `json:"Cores,omitempty" xml:"Cores,omitempty"`
	// The ID of the ECS instance.
	//
	// example:
	//
	// i-bp18ifsr1tu1dx39****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The region ID of the asset instance.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The UUID of the asset instance, which is the UUID of the Server Guard agent.
	//
	// > You can call the [DescribeCloudCenterInstances](~~DescribeCloudCenterInstances~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 1587bedb-fdb4-48c4-9330-****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s InitSasPostPaidAsyncRequestInstances) String() string {
	return dara.Prettify(s)
}

func (s InitSasPostPaidAsyncRequestInstances) GoString() string {
	return s.String()
}

func (s *InitSasPostPaidAsyncRequestInstances) GetCores() *int32 {
	return s.Cores
}

func (s *InitSasPostPaidAsyncRequestInstances) GetInstanceId() *string {
	return s.InstanceId
}

func (s *InitSasPostPaidAsyncRequestInstances) GetRegionId() *string {
	return s.RegionId
}

func (s *InitSasPostPaidAsyncRequestInstances) GetUuid() *string {
	return s.Uuid
}

func (s *InitSasPostPaidAsyncRequestInstances) SetCores(v int32) *InitSasPostPaidAsyncRequestInstances {
	s.Cores = &v
	return s
}

func (s *InitSasPostPaidAsyncRequestInstances) SetInstanceId(v string) *InitSasPostPaidAsyncRequestInstances {
	s.InstanceId = &v
	return s
}

func (s *InitSasPostPaidAsyncRequestInstances) SetRegionId(v string) *InitSasPostPaidAsyncRequestInstances {
	s.RegionId = &v
	return s
}

func (s *InitSasPostPaidAsyncRequestInstances) SetUuid(v string) *InitSasPostPaidAsyncRequestInstances {
	s.Uuid = &v
	return s
}

func (s *InitSasPostPaidAsyncRequestInstances) Validate() error {
	return dara.Validate(s)
}
