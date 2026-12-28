// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetValidDeductInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *GetValidDeductInstancesRequest
	GetInstanceId() *string
	SetModules(v string) *GetValidDeductInstancesRequest
	GetModules() *string
	SetResourceDirectoryAccountId(v int64) *GetValidDeductInstancesRequest
	GetResourceDirectoryAccountId() *int64
	SetStatus(v int32) *GetValidDeductInstancesRequest
	GetStatus() *int32
}

type GetValidDeductInstancesRequest struct {
	// Instance ID of the resource plan instance. You can call the [QueryResourcePackageInstances](https://www.alibabacloud.com/help/en/user-center/developer-reference/api-bssopenapi-2017-12-14-queryresourcepackageinstances) operation to query instance ID.
	//
	// example:
	//
	// sas_cspm_dp_cn-***80001
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The code of the resource plan name. Valid values:
	//
	// - **sas_vul_dp_cn**: vulnerability resource plan
	//
	// - **sas_cspm_dp_cn**: CSPM resource plan
	//
	// - **sas_viruspackage_dp_cn**: Anti-virus Edition resource plan
	//
	// example:
	//
	// sas_vul_dp_cn
	Modules *string `json:"Modules,omitempty" xml:"Modules,omitempty"`
	// The ID of the member accounts in the resource folder. The ID is an Alibaba Cloud account ID.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The status of the resource plan. Default value: valid. This parameter cannot be modified.
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s GetValidDeductInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s GetValidDeductInstancesRequest) GoString() string {
	return s.String()
}

func (s *GetValidDeductInstancesRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetValidDeductInstancesRequest) GetModules() *string {
	return s.Modules
}

func (s *GetValidDeductInstancesRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetValidDeductInstancesRequest) GetStatus() *int32 {
	return s.Status
}

func (s *GetValidDeductInstancesRequest) SetInstanceId(v string) *GetValidDeductInstancesRequest {
	s.InstanceId = &v
	return s
}

func (s *GetValidDeductInstancesRequest) SetModules(v string) *GetValidDeductInstancesRequest {
	s.Modules = &v
	return s
}

func (s *GetValidDeductInstancesRequest) SetResourceDirectoryAccountId(v int64) *GetValidDeductInstancesRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetValidDeductInstancesRequest) SetStatus(v int32) *GetValidDeductInstancesRequest {
	s.Status = &v
	return s
}

func (s *GetValidDeductInstancesRequest) Validate() error {
	return dara.Validate(s)
}
