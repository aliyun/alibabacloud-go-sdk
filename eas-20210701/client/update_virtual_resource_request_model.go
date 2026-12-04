// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateVirtualResourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDisableSpotProtectionPeriod(v bool) *UpdateVirtualResourceRequest
	GetDisableSpotProtectionPeriod() *bool
	SetResources(v []*UpdateVirtualResourceRequestResources) *UpdateVirtualResourceRequest
	GetResources() []*UpdateVirtualResourceRequestResources
	SetVirtualResourceName(v string) *UpdateVirtualResourceRequest
	GetVirtualResourceName() *string
}

type UpdateVirtualResourceRequest struct {
	// Specifies whether to disable the protection period for spot instances.
	//
	// example:
	//
	// true
	DisableSpotProtectionPeriod *bool `json:"DisableSpotProtectionPeriod,omitempty" xml:"DisableSpotProtectionPeriod,omitempty"`
	// The list of resources contained in the virtual resource group.
	//
	// 	Notice: If specified, the previous data will be overwritten.</notice>
	Resources []*UpdateVirtualResourceRequestResources `json:"Resources,omitempty" xml:"Resources,omitempty" type:"Repeated"`
	// The new name of the virtual resource group.
	//
	// example:
	//
	// NewMyVirtualResource
	VirtualResourceName *string `json:"VirtualResourceName,omitempty" xml:"VirtualResourceName,omitempty"`
}

func (s UpdateVirtualResourceRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateVirtualResourceRequest) GoString() string {
	return s.String()
}

func (s *UpdateVirtualResourceRequest) GetDisableSpotProtectionPeriod() *bool {
	return s.DisableSpotProtectionPeriod
}

func (s *UpdateVirtualResourceRequest) GetResources() []*UpdateVirtualResourceRequestResources {
	return s.Resources
}

func (s *UpdateVirtualResourceRequest) GetVirtualResourceName() *string {
	return s.VirtualResourceName
}

func (s *UpdateVirtualResourceRequest) SetDisableSpotProtectionPeriod(v bool) *UpdateVirtualResourceRequest {
	s.DisableSpotProtectionPeriod = &v
	return s
}

func (s *UpdateVirtualResourceRequest) SetResources(v []*UpdateVirtualResourceRequestResources) *UpdateVirtualResourceRequest {
	s.Resources = v
	return s
}

func (s *UpdateVirtualResourceRequest) SetVirtualResourceName(v string) *UpdateVirtualResourceRequest {
	s.VirtualResourceName = &v
	return s
}

func (s *UpdateVirtualResourceRequest) Validate() error {
	if s.Resources != nil {
		for _, item := range s.Resources {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateVirtualResourceRequestResources struct {
	// The instance type of the public resource group.
	//
	// 	Notice: You must specify exactly one of the InstanceType, ResourceId, and QuotaId fields.</notice>
	//
	// example:
	//
	// ecs.s6-c1m2.xlarge
	InstanceType *string `json:"InstanceType,omitempty" xml:"InstanceType,omitempty"`
	// The resource scheduling priority. A larger value indicates a higher scheduling priority.
	//
	// example:
	//
	// 6
	Priority *int32 `json:"Priority,omitempty" xml:"Priority,omitempty"`
	// The Lingjun resource quota ID.
	//
	// 	Notice: You must specify exactly one of the InstanceType, ResourceId, and QuotaId fields.</notice>
	//
	// example:
	//
	// quota185lqf994k6
	QuotaId *string `json:"QuotaId,omitempty" xml:"QuotaId,omitempty"`
	// The region where the resource resides.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
	// The ID of the dedicated resource group. For more information about how to query the ID of a dedicated resource group, see [ListResources](https://help.aliyun.com/document_detail/412133.html).
	//
	// 	Notice: You must specify exactly one of the InstanceType, ResourceId, and QuotaId fields.</notice>
	//
	// example:
	//
	// eas-r-g55ieatgg3butwrn7a
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// The maximum price for spot instances in the public resource group.
	//
	// <notice>If this parameter is not specified, spot instances are not used.</notice>
	//
	// example:
	//
	// 10.05
	SpotPriceLimit *float32 `json:"SpotPriceLimit,omitempty" xml:"SpotPriceLimit,omitempty"`
}

func (s UpdateVirtualResourceRequestResources) String() string {
	return dara.Prettify(s)
}

func (s UpdateVirtualResourceRequestResources) GoString() string {
	return s.String()
}

func (s *UpdateVirtualResourceRequestResources) GetInstanceType() *string {
	return s.InstanceType
}

func (s *UpdateVirtualResourceRequestResources) GetPriority() *int32 {
	return s.Priority
}

func (s *UpdateVirtualResourceRequestResources) GetQuotaId() *string {
	return s.QuotaId
}

func (s *UpdateVirtualResourceRequestResources) GetRegion() *string {
	return s.Region
}

func (s *UpdateVirtualResourceRequestResources) GetResourceId() *string {
	return s.ResourceId
}

func (s *UpdateVirtualResourceRequestResources) GetSpotPriceLimit() *float32 {
	return s.SpotPriceLimit
}

func (s *UpdateVirtualResourceRequestResources) SetInstanceType(v string) *UpdateVirtualResourceRequestResources {
	s.InstanceType = &v
	return s
}

func (s *UpdateVirtualResourceRequestResources) SetPriority(v int32) *UpdateVirtualResourceRequestResources {
	s.Priority = &v
	return s
}

func (s *UpdateVirtualResourceRequestResources) SetQuotaId(v string) *UpdateVirtualResourceRequestResources {
	s.QuotaId = &v
	return s
}

func (s *UpdateVirtualResourceRequestResources) SetRegion(v string) *UpdateVirtualResourceRequestResources {
	s.Region = &v
	return s
}

func (s *UpdateVirtualResourceRequestResources) SetResourceId(v string) *UpdateVirtualResourceRequestResources {
	s.ResourceId = &v
	return s
}

func (s *UpdateVirtualResourceRequestResources) SetSpotPriceLimit(v float32) *UpdateVirtualResourceRequestResources {
	s.SpotPriceLimit = &v
	return s
}

func (s *UpdateVirtualResourceRequestResources) Validate() error {
	return dara.Validate(s)
}
