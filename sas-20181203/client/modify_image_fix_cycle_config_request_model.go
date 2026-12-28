// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyImageFixCycleConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetImageFixCycle(v int32) *ModifyImageFixCycleConfigRequest
	GetImageFixCycle() *int32
	SetImageFixSwitch(v string) *ModifyImageFixCycleConfigRequest
	GetImageFixSwitch() *string
	SetImageFixTarget(v string) *ModifyImageFixCycleConfigRequest
	GetImageFixTarget() *string
	SetImageTimeRange(v int32) *ModifyImageFixCycleConfigRequest
	GetImageTimeRange() *int32
	SetResourceDirectoryAccountId(v int64) *ModifyImageFixCycleConfigRequest
	GetResourceDirectoryAccountId() *int64
}

type ModifyImageFixCycleConfigRequest struct {
	// The scheduled fix cycle. Unit: days.
	//
	// example:
	//
	// 7
	ImageFixCycle *int32 `json:"ImageFixCycle,omitempty" xml:"ImageFixCycle,omitempty"`
	// The scheduled image fix switch.
	//
	// - **on**: Enabled.
	//
	// - **off**: Disabled.
	//
	// example:
	//
	// on
	ImageFixSwitch *string `json:"ImageFixSwitch,omitempty" xml:"ImageFixSwitch,omitempty"`
	// The scope of scheduled image fixes. This parameter is in JSON format and includes the following fields:
	//
	// - **type**: The target type. Fixed value: repo.
	//
	// - **target**: The target content. Format: namespace/image repository.
	//
	// This parameter is required when ImageFixSwitch is set to on. If this parameter is not provided, the service returns HTTP 400, error code -101, and the error message "illegal parameter, param is fixTarget".
	//
	// example:
	//
	// {\"type\":\"repo\",\"target\":[\"cdp-uat/zentao\",\"qa-dac/yyuan9\",\"cafdms-qa/xxl-job-admin\"]}
	ImageFixTarget *string `json:"ImageFixTarget,omitempty" xml:"ImageFixTarget,omitempty"`
	// The time range during which the image was modified. Unit: days.
	//
	// example:
	//
	// 30
	ImageTimeRange *int32 `json:"ImageTimeRange,omitempty" xml:"ImageTimeRange,omitempty"`
	// The ID of the resource folder member account (Alibaba Cloud account).
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ModifyImageFixCycleConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyImageFixCycleConfigRequest) GoString() string {
	return s.String()
}

func (s *ModifyImageFixCycleConfigRequest) GetImageFixCycle() *int32 {
	return s.ImageFixCycle
}

func (s *ModifyImageFixCycleConfigRequest) GetImageFixSwitch() *string {
	return s.ImageFixSwitch
}

func (s *ModifyImageFixCycleConfigRequest) GetImageFixTarget() *string {
	return s.ImageFixTarget
}

func (s *ModifyImageFixCycleConfigRequest) GetImageTimeRange() *int32 {
	return s.ImageTimeRange
}

func (s *ModifyImageFixCycleConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyImageFixCycleConfigRequest) SetImageFixCycle(v int32) *ModifyImageFixCycleConfigRequest {
	s.ImageFixCycle = &v
	return s
}

func (s *ModifyImageFixCycleConfigRequest) SetImageFixSwitch(v string) *ModifyImageFixCycleConfigRequest {
	s.ImageFixSwitch = &v
	return s
}

func (s *ModifyImageFixCycleConfigRequest) SetImageFixTarget(v string) *ModifyImageFixCycleConfigRequest {
	s.ImageFixTarget = &v
	return s
}

func (s *ModifyImageFixCycleConfigRequest) SetImageTimeRange(v int32) *ModifyImageFixCycleConfigRequest {
	s.ImageTimeRange = &v
	return s
}

func (s *ModifyImageFixCycleConfigRequest) SetResourceDirectoryAccountId(v int64) *ModifyImageFixCycleConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyImageFixCycleConfigRequest) Validate() error {
	return dara.Validate(s)
}
