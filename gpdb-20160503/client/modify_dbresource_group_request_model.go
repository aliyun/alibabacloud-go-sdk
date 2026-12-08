// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDBResourceGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *ModifyDBResourceGroupRequest
	GetDBInstanceId() *string
	SetOwnerId(v int64) *ModifyDBResourceGroupRequest
	GetOwnerId() *int64
	SetResourceGroupItems(v []*ModifyDBResourceGroupRequestResourceGroupItems) *ModifyDBResourceGroupRequest
	GetResourceGroupItems() []*ModifyDBResourceGroupRequestResourceGroupItems
}

type ModifyDBResourceGroupRequest struct {
	// The ID of the instance.
	//
	// > You can call the [DescribeDBInstances](https://help.aliyun.com/document_detail/86911.html) operation to query the details of all AnalyticDB for PostgreSQL instances in a specified region, including instance IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// gp-xxxxxxxxx
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	OwnerId      *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The details of the resource groups.
	//
	// This parameter is required.
	ResourceGroupItems []*ModifyDBResourceGroupRequestResourceGroupItems `json:"ResourceGroupItems,omitempty" xml:"ResourceGroupItems,omitempty" type:"Repeated"`
}

func (s ModifyDBResourceGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyDBResourceGroupRequest) GoString() string {
	return s.String()
}

func (s *ModifyDBResourceGroupRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *ModifyDBResourceGroupRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *ModifyDBResourceGroupRequest) GetResourceGroupItems() []*ModifyDBResourceGroupRequestResourceGroupItems {
	return s.ResourceGroupItems
}

func (s *ModifyDBResourceGroupRequest) SetDBInstanceId(v string) *ModifyDBResourceGroupRequest {
	s.DBInstanceId = &v
	return s
}

func (s *ModifyDBResourceGroupRequest) SetOwnerId(v int64) *ModifyDBResourceGroupRequest {
	s.OwnerId = &v
	return s
}

func (s *ModifyDBResourceGroupRequest) SetResourceGroupItems(v []*ModifyDBResourceGroupRequestResourceGroupItems) *ModifyDBResourceGroupRequest {
	s.ResourceGroupItems = v
	return s
}

func (s *ModifyDBResourceGroupRequest) Validate() error {
	if s.ResourceGroupItems != nil {
		for _, item := range s.ResourceGroupItems {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ModifyDBResourceGroupRequestResourceGroupItems struct {
	// The configuration of the resource group.
	//
	// > 1. CpuRateLimit: the percentage of CPU resources available to the resource group. Unit: %.
	//
	// > 2. MemoryLimit: the percentage of memory resources available to the resource group. Unit: %.
	//
	// > 3. MemorySharedQuota: the percentage of memory resources shared among transactions submitted to the resource group. Unit: %. Default value: 80.
	//
	// > 4. MemorySpillRatio: the memory usage threshold for memory-intensive transactions. When a transaction reaches this threshold, it spills to disk. Unit: %. Default value: 0.
	//
	// > 5. Concurrency: the maximum concurrency allowed for the resource group. Default value: 20.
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

func (s ModifyDBResourceGroupRequestResourceGroupItems) String() string {
	return dara.Prettify(s)
}

func (s ModifyDBResourceGroupRequestResourceGroupItems) GoString() string {
	return s.String()
}

func (s *ModifyDBResourceGroupRequestResourceGroupItems) GetResourceGroupConfig() *string {
	return s.ResourceGroupConfig
}

func (s *ModifyDBResourceGroupRequestResourceGroupItems) GetResourceGroupName() *string {
	return s.ResourceGroupName
}

func (s *ModifyDBResourceGroupRequestResourceGroupItems) SetResourceGroupConfig(v string) *ModifyDBResourceGroupRequestResourceGroupItems {
	s.ResourceGroupConfig = &v
	return s
}

func (s *ModifyDBResourceGroupRequestResourceGroupItems) SetResourceGroupName(v string) *ModifyDBResourceGroupRequestResourceGroupItems {
	s.ResourceGroupName = &v
	return s
}

func (s *ModifyDBResourceGroupRequestResourceGroupItems) Validate() error {
	return dara.Validate(s)
}
