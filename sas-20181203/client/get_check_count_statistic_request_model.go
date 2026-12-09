// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCheckCountStatisticRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *GetCheckCountStatisticRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *GetCheckCountStatisticRequest
	GetResourceDirectoryAccountId() *int64
	SetStatisticType(v string) *GetCheckCountStatisticRequest
	GetStatisticType() *string
	SetTaskSources(v []*string) *GetCheckCountStatisticRequest
	GetTaskSources() []*string
	SetVendors(v []*string) *GetCheckCountStatisticRequest
	GetVendors() []*string
}

type GetCheckCountStatisticRequest struct {
	// The language.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member accounts in the resource folder. This is an Alibaba Cloud account ID.
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The data statistics type. Valid values:
	//
	// - **user**: The top 5 over-authorized users.
	//
	// - **role**: The top 5 over-authorized roles.
	//
	// - **instance**: The top 5 risky cloud services.
	//
	// - **host**: The top 5 servers with baseline risks.
	//
	// example:
	//
	// instance
	StatisticType *string `json:"StatisticType,omitempty" xml:"StatisticType,omitempty"`
	// The task source.
	//
	// example:
	//
	// ["YAO_CHI"]
	TaskSources []*string `json:"TaskSources,omitempty" xml:"TaskSources,omitempty" type:"Repeated"`
	// The list of cloud service providers.
	Vendors []*string `json:"Vendors,omitempty" xml:"Vendors,omitempty" type:"Repeated"`
}

func (s GetCheckCountStatisticRequest) String() string {
	return dara.Prettify(s)
}

func (s GetCheckCountStatisticRequest) GoString() string {
	return s.String()
}

func (s *GetCheckCountStatisticRequest) GetLang() *string {
	return s.Lang
}

func (s *GetCheckCountStatisticRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetCheckCountStatisticRequest) GetStatisticType() *string {
	return s.StatisticType
}

func (s *GetCheckCountStatisticRequest) GetTaskSources() []*string {
	return s.TaskSources
}

func (s *GetCheckCountStatisticRequest) GetVendors() []*string {
	return s.Vendors
}

func (s *GetCheckCountStatisticRequest) SetLang(v string) *GetCheckCountStatisticRequest {
	s.Lang = &v
	return s
}

func (s *GetCheckCountStatisticRequest) SetResourceDirectoryAccountId(v int64) *GetCheckCountStatisticRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetCheckCountStatisticRequest) SetStatisticType(v string) *GetCheckCountStatisticRequest {
	s.StatisticType = &v
	return s
}

func (s *GetCheckCountStatisticRequest) SetTaskSources(v []*string) *GetCheckCountStatisticRequest {
	s.TaskSources = v
	return s
}

func (s *GetCheckCountStatisticRequest) SetVendors(v []*string) *GetCheckCountStatisticRequest {
	s.Vendors = v
	return s
}

func (s *GetCheckCountStatisticRequest) Validate() error {
	return dara.Validate(s)
}
