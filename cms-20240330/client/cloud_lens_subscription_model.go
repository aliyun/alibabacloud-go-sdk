// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCloudLensSubscription interface {
	dara.Model
	String() string
	GoString() string
	SetAutoIntegration(v bool) *CloudLensSubscription
	GetAutoIntegration() *bool
	SetBindStorageInstanceId(v string) *CloudLensSubscription
	GetBindStorageInstanceId() *string
	SetEdition(v string) *CloudLensSubscription
	GetEdition() *string
	SetEntityType(v string) *CloudLensSubscription
	GetEntityType() *string
	SetInstanceId(v string) *CloudLensSubscription
	GetInstanceId() *string
	SetOwnerInstanceId(v string) *CloudLensSubscription
	GetOwnerInstanceId() *string
	SetProduct(v string) *CloudLensSubscription
	GetProduct() *string
	SetRegionId(v string) *CloudLensSubscription
	GetRegionId() *string
	SetScope(v string) *CloudLensSubscription
	GetScope() *string
	SetSource(v string) *CloudLensSubscription
	GetSource() *string
	SetStatus(v string) *CloudLensSubscription
	GetStatus() *string
	SetSubscriptionId(v string) *CloudLensSubscription
	GetSubscriptionId() *string
	SetWorkspace(v string) *CloudLensSubscription
	GetWorkspace() *string
}

type CloudLensSubscription struct {
	// example:
	//
	// true
	AutoIntegration *bool `json:"autoIntegration,omitempty" xml:"autoIntegration,omitempty"`
	// example:
	//
	// rw-abcd
	BindStorageInstanceId *string `json:"bindStorageInstanceId,omitempty" xml:"bindStorageInstanceId,omitempty"`
	// example:
	//
	// CS_CloudLens
	Edition *string `json:"edition,omitempty" xml:"edition,omitempty"`
	// example:
	//
	// acs.ack.cluster
	EntityType *string `json:"entityType,omitempty" xml:"entityType,omitempty"`
	// example:
	//
	// c123...
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// example:
	//
	// ca22ssx
	OwnerInstanceId *string `json:"ownerInstanceId,omitempty" xml:"ownerInstanceId,omitempty"`
	// example:
	//
	// ack
	Product *string `json:"product,omitempty" xml:"product,omitempty"`
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// example:
	//
	// INSTANCE
	Scope *string `json:"scope,omitempty" xml:"scope,omitempty"`
	// example:
	//
	// MANUAL
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
	// example:
	//
	// Enabled
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// example:
	//
	// cls-xxxxxxxx
	SubscriptionId *string `json:"subscriptionId,omitempty" xml:"subscriptionId,omitempty"`
	// example:
	//
	// default-cms-123456-cn-hangzhou
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s CloudLensSubscription) String() string {
	return dara.Prettify(s)
}

func (s CloudLensSubscription) GoString() string {
	return s.String()
}

func (s *CloudLensSubscription) GetAutoIntegration() *bool {
	return s.AutoIntegration
}

func (s *CloudLensSubscription) GetBindStorageInstanceId() *string {
	return s.BindStorageInstanceId
}

func (s *CloudLensSubscription) GetEdition() *string {
	return s.Edition
}

func (s *CloudLensSubscription) GetEntityType() *string {
	return s.EntityType
}

func (s *CloudLensSubscription) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CloudLensSubscription) GetOwnerInstanceId() *string {
	return s.OwnerInstanceId
}

func (s *CloudLensSubscription) GetProduct() *string {
	return s.Product
}

func (s *CloudLensSubscription) GetRegionId() *string {
	return s.RegionId
}

func (s *CloudLensSubscription) GetScope() *string {
	return s.Scope
}

func (s *CloudLensSubscription) GetSource() *string {
	return s.Source
}

func (s *CloudLensSubscription) GetStatus() *string {
	return s.Status
}

func (s *CloudLensSubscription) GetSubscriptionId() *string {
	return s.SubscriptionId
}

func (s *CloudLensSubscription) GetWorkspace() *string {
	return s.Workspace
}

func (s *CloudLensSubscription) SetAutoIntegration(v bool) *CloudLensSubscription {
	s.AutoIntegration = &v
	return s
}

func (s *CloudLensSubscription) SetBindStorageInstanceId(v string) *CloudLensSubscription {
	s.BindStorageInstanceId = &v
	return s
}

func (s *CloudLensSubscription) SetEdition(v string) *CloudLensSubscription {
	s.Edition = &v
	return s
}

func (s *CloudLensSubscription) SetEntityType(v string) *CloudLensSubscription {
	s.EntityType = &v
	return s
}

func (s *CloudLensSubscription) SetInstanceId(v string) *CloudLensSubscription {
	s.InstanceId = &v
	return s
}

func (s *CloudLensSubscription) SetOwnerInstanceId(v string) *CloudLensSubscription {
	s.OwnerInstanceId = &v
	return s
}

func (s *CloudLensSubscription) SetProduct(v string) *CloudLensSubscription {
	s.Product = &v
	return s
}

func (s *CloudLensSubscription) SetRegionId(v string) *CloudLensSubscription {
	s.RegionId = &v
	return s
}

func (s *CloudLensSubscription) SetScope(v string) *CloudLensSubscription {
	s.Scope = &v
	return s
}

func (s *CloudLensSubscription) SetSource(v string) *CloudLensSubscription {
	s.Source = &v
	return s
}

func (s *CloudLensSubscription) SetStatus(v string) *CloudLensSubscription {
	s.Status = &v
	return s
}

func (s *CloudLensSubscription) SetSubscriptionId(v string) *CloudLensSubscription {
	s.SubscriptionId = &v
	return s
}

func (s *CloudLensSubscription) SetWorkspace(v string) *CloudLensSubscription {
	s.Workspace = &v
	return s
}

func (s *CloudLensSubscription) Validate() error {
	return dara.Validate(s)
}
