// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDBResourceGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *CreateDBResourceGroupRequest
	GetDBInstanceId() *string
	SetOwnerId(v int64) *CreateDBResourceGroupRequest
	GetOwnerId() *int64
	SetResourceGroupConfig(v string) *CreateDBResourceGroupRequest
	GetResourceGroupConfig() *string
	SetResourceGroupName(v string) *CreateDBResourceGroupRequest
	GetResourceGroupName() *string
}

type CreateDBResourceGroupRequest struct {
	// The instance ID.
	//
	// > You can call the [DescribeDBInstances](https://help.aliyun.com/document_detail/86911.html) operation to query the details of all AnalyticDB for PostgreSQL instances in a region, including instance IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// gp-xxxxxxxxx
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	OwnerId      *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The resource group configuration.
	//
	// > 1. CpuRateLimit: the percentage of CPU resources available to the resource group. Unit: %.
	//
	// > 2. MemoryLimit: the percentage of memory resources available to the resource group. Unit: %.
	//
	// > 3. MemorySharedQuota: the percentage of memory resources shared among transactions submitted to the resource group. Unit: %. Default value: 80.
	//
	// > 4. MemorySpillRatio: the memory usage threshold for memory-intensive transactions. When a transaction reaches this threshold, it spills to disk. Unit: %. Default value: 0.
	//
	// > 5. Concurrency: the maximum number of concurrent transactions allowed for the resource group. Default value: 20.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"CpuRateLimit":10,"MemoryLimit":12,"MemorySharedQuota":20,"MemorySpillRatio":75,"Concurrency":3}
	ResourceGroupConfig *string `json:"ResourceGroupConfig,omitempty" xml:"ResourceGroupConfig,omitempty"`
	// The name of the resource group.
	//
	// This parameter is required.
	//
	// example:
	//
	// testgroup
	ResourceGroupName *string `json:"ResourceGroupName,omitempty" xml:"ResourceGroupName,omitempty"`
}

func (s CreateDBResourceGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDBResourceGroupRequest) GoString() string {
	return s.String()
}

func (s *CreateDBResourceGroupRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *CreateDBResourceGroupRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *CreateDBResourceGroupRequest) GetResourceGroupConfig() *string {
	return s.ResourceGroupConfig
}

func (s *CreateDBResourceGroupRequest) GetResourceGroupName() *string {
	return s.ResourceGroupName
}

func (s *CreateDBResourceGroupRequest) SetDBInstanceId(v string) *CreateDBResourceGroupRequest {
	s.DBInstanceId = &v
	return s
}

func (s *CreateDBResourceGroupRequest) SetOwnerId(v int64) *CreateDBResourceGroupRequest {
	s.OwnerId = &v
	return s
}

func (s *CreateDBResourceGroupRequest) SetResourceGroupConfig(v string) *CreateDBResourceGroupRequest {
	s.ResourceGroupConfig = &v
	return s
}

func (s *CreateDBResourceGroupRequest) SetResourceGroupName(v string) *CreateDBResourceGroupRequest {
	s.ResourceGroupName = &v
	return s
}

func (s *CreateDBResourceGroupRequest) Validate() error {
	return dara.Validate(s)
}
