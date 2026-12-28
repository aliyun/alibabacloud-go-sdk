// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribePropertyScheduleConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribePropertyScheduleConfigRequest
	GetResourceDirectoryAccountId() *int64
	SetType(v string) *DescribePropertyScheduleConfigRequest
	GetType() *string
}

type DescribePropertyScheduleConfigRequest struct {
	// The ID of the member accounts in the resource folder. The ID is an Alibaba Cloud account ID.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The type of Asset Fingerprints for the automatic collection frequency. Valid values:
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
	// - **scheduler_sca_period**: middleware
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
	// scheduler_autorun_period
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribePropertyScheduleConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribePropertyScheduleConfigRequest) GoString() string {
	return s.String()
}

func (s *DescribePropertyScheduleConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribePropertyScheduleConfigRequest) GetType() *string {
	return s.Type
}

func (s *DescribePropertyScheduleConfigRequest) SetResourceDirectoryAccountId(v int64) *DescribePropertyScheduleConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribePropertyScheduleConfigRequest) SetType(v string) *DescribePropertyScheduleConfigRequest {
	s.Type = &v
	return s
}

func (s *DescribePropertyScheduleConfigRequest) Validate() error {
	return dara.Validate(s)
}
