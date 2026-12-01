// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableSiteMonitorsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDryRun(v bool) *DisableSiteMonitorsRequest
	GetDryRun() *bool
	SetRegionId(v string) *DisableSiteMonitorsRequest
	GetRegionId() *string
	SetTaskIds(v string) *DisableSiteMonitorsRequest
	GetTaskIds() *string
}

type DisableSiteMonitorsRequest struct {
	// Specifies whether to perform a dry run. Valid values:
	//
	// - true: performs a dry run. The system validates parameters, permissions, resources, quotas, and dependencies. No resources are created or modified, and no probes, billing, or notifications are triggered. If the validation passes, an HTTP 400 error with the DryRunOperation code is returned. If the validation fails, the actual business error is returned.
	//
	// - false: performs the actual operation.
	//
	// Default value: false.
	DryRun   *bool   `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The IDs of the site monitoring tasks. Separate multiple IDs with commas (,).
	//
	// This parameter is required.
	//
	// example:
	//
	// 49f7b317-7645-4cc9-94fd-ea42e522****,49f7b317-7645-4cc9-94fd-ea42e522****
	TaskIds *string `json:"TaskIds,omitempty" xml:"TaskIds,omitempty"`
}

func (s DisableSiteMonitorsRequest) String() string {
	return dara.Prettify(s)
}

func (s DisableSiteMonitorsRequest) GoString() string {
	return s.String()
}

func (s *DisableSiteMonitorsRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *DisableSiteMonitorsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DisableSiteMonitorsRequest) GetTaskIds() *string {
	return s.TaskIds
}

func (s *DisableSiteMonitorsRequest) SetDryRun(v bool) *DisableSiteMonitorsRequest {
	s.DryRun = &v
	return s
}

func (s *DisableSiteMonitorsRequest) SetRegionId(v string) *DisableSiteMonitorsRequest {
	s.RegionId = &v
	return s
}

func (s *DisableSiteMonitorsRequest) SetTaskIds(v string) *DisableSiteMonitorsRequest {
	s.TaskIds = &v
	return s
}

func (s *DisableSiteMonitorsRequest) Validate() error {
	return dara.Validate(s)
}
