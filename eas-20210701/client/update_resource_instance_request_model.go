// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateResourceInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAction(v string) *UpdateResourceInstanceRequest
	GetAction() *string
	SetNewDiskPerformanceLevel(v string) *UpdateResourceInstanceRequest
	GetNewDiskPerformanceLevel() *string
	SetNewDiskSize(v string) *UpdateResourceInstanceRequest
	GetNewDiskSize() *string
	SetReason(v string) *UpdateResourceInstanceRequest
	GetReason() *string
}

type UpdateResourceInstanceRequest struct {
	// Updates the scheduling behavior of machine instances in a dedicated resource group. Valid values:
	//
	// - Uncordon: Allows services to be scheduled to this instance.
	//
	// - Cordon: Prevents services from being scheduled to this instance.
	//
	// - Drain: Evicts service instances that are already scheduled to this instance.
	//
	// - ResizeDisk: Expands the system cloud disk.
	//
	// - UpgradeDiskPerformanceLevel: Upgrades the performance level (PL) of the system cloud disk.
	//
	// This parameter is required.
	//
	// example:
	//
	// Cordon
	Action *string `json:"Action,omitempty" xml:"Action,omitempty"`
	// The performance level (PL) of the system cloud disk after the upgrade. This parameter takes effect only when Action is set to UpgradeDiskPerformanceLevel.
	//
	// example:
	//
	// PL2
	NewDiskPerformanceLevel *string `json:"NewDiskPerformanceLevel,omitempty" xml:"NewDiskPerformanceLevel,omitempty"`
	// The size of the system cloud disk after expansion. Unit: GiB. This parameter takes effect only when Action is set to ResizeDisk.
	//
	// example:
	//
	// 500
	NewDiskSize *string `json:"NewDiskSize,omitempty" xml:"NewDiskSize,omitempty"`
	// The reason for the operation. This parameter takes effect only when Action is set to Cordon or Drain.
	//
	// example:
	//
	// Node maintenance
	Reason *string `json:"Reason,omitempty" xml:"Reason,omitempty"`
}

func (s UpdateResourceInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateResourceInstanceRequest) GoString() string {
	return s.String()
}

func (s *UpdateResourceInstanceRequest) GetAction() *string {
	return s.Action
}

func (s *UpdateResourceInstanceRequest) GetNewDiskPerformanceLevel() *string {
	return s.NewDiskPerformanceLevel
}

func (s *UpdateResourceInstanceRequest) GetNewDiskSize() *string {
	return s.NewDiskSize
}

func (s *UpdateResourceInstanceRequest) GetReason() *string {
	return s.Reason
}

func (s *UpdateResourceInstanceRequest) SetAction(v string) *UpdateResourceInstanceRequest {
	s.Action = &v
	return s
}

func (s *UpdateResourceInstanceRequest) SetNewDiskPerformanceLevel(v string) *UpdateResourceInstanceRequest {
	s.NewDiskPerformanceLevel = &v
	return s
}

func (s *UpdateResourceInstanceRequest) SetNewDiskSize(v string) *UpdateResourceInstanceRequest {
	s.NewDiskSize = &v
	return s
}

func (s *UpdateResourceInstanceRequest) SetReason(v string) *UpdateResourceInstanceRequest {
	s.Reason = &v
	return s
}

func (s *UpdateResourceInstanceRequest) Validate() error {
	return dara.Validate(s)
}
