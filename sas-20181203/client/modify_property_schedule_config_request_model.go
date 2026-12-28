// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyPropertyScheduleConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *ModifyPropertyScheduleConfigRequest
	GetResourceDirectoryAccountId() *int64
	SetScheduleTime(v string) *ModifyPropertyScheduleConfigRequest
	GetScheduleTime() *string
	SetType(v string) *ModifyPropertyScheduleConfigRequest
	GetType() *string
}

type ModifyPropertyScheduleConfigRequest struct {
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The collection frequency of Asset Fingerprints. Valid values:
	//
	// - **0**: disabled. No periodic automatic collection of Asset Fingerprints is performed.
	//
	// - **1**: collected once every hour
	//
	// - **3**: collected once every 3 hours
	//
	// - **12**: collected once every 12 hours
	//
	// - **24**: collected once a day
	//
	// - **168**: collected once every 7 days
	//
	// This parameter is required.
	//
	// example:
	//
	// 3
	ScheduleTime *string `json:"ScheduleTime,omitempty" xml:"ScheduleTime,omitempty"`
	// The type of Asset Fingerprints for which the automatic collection frequency is to be modified. Valid values:
	//
	// - **scheduler_port_period**: listening ports
	//
	// - **scheduler_process_period**: running processes
	//
	// - **scheduler_account_period**: account assets
	//
	// - **scheduler_software_period**: software assets
	//
	// - **scheduler_cron_period**: scheduled tasks
	//
	// - **scheduler_sca_period**: middleware, databases, and web services
	//
	// - **scheduler_autorun_period**: startup items
	//
	// - **scheduler_lkm_period**: kernel modules
	//
	// - **scheduler_sca_proxy_period**: web sites
	//
	// This parameter is required.
	//
	// example:
	//
	// scheduler_port_period
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ModifyPropertyScheduleConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyPropertyScheduleConfigRequest) GoString() string {
	return s.String()
}

func (s *ModifyPropertyScheduleConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyPropertyScheduleConfigRequest) GetScheduleTime() *string {
	return s.ScheduleTime
}

func (s *ModifyPropertyScheduleConfigRequest) GetType() *string {
	return s.Type
}

func (s *ModifyPropertyScheduleConfigRequest) SetResourceDirectoryAccountId(v int64) *ModifyPropertyScheduleConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyPropertyScheduleConfigRequest) SetScheduleTime(v string) *ModifyPropertyScheduleConfigRequest {
	s.ScheduleTime = &v
	return s
}

func (s *ModifyPropertyScheduleConfigRequest) SetType(v string) *ModifyPropertyScheduleConfigRequest {
	s.Type = &v
	return s
}

func (s *ModifyPropertyScheduleConfigRequest) Validate() error {
	return dara.Validate(s)
}
