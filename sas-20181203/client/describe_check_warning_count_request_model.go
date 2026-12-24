// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCheckWarningCountRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCheckId(v int64) *DescribeCheckWarningCountRequest
	GetCheckId() *int64
	SetResourceDirectoryAccountId(v int64) *DescribeCheckWarningCountRequest
	GetResourceDirectoryAccountId() *int64
	SetRiskId(v int64) *DescribeCheckWarningCountRequest
	GetRiskId() *int64
	SetStatus(v int32) *DescribeCheckWarningCountRequest
	GetStatus() *int32
}

type DescribeCheckWarningCountRequest struct {
	// The ID of the check item.
	//
	// > You can call the [ListCheckItemWarningSummary](~~ListCheckItemWarningSummary~~) operation to obtain the ID of the check item.
	//
	// example:
	//
	// 926
	CheckId *int64 `json:"CheckId,omitempty" xml:"CheckId,omitempty"`
	// The ID of the member accounts in the resource folder. This is an Alibaba Cloud account.
	//
	// >Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The ID of the risk item.
	//
	// > You can call the [DescribeCheckWarningSummary](~~DescribeCheckWarningSummary~~) operation to obtain the ID of the risk item.
	//
	// example:
	//
	// 43
	RiskId *int64 `json:"RiskId,omitempty" xml:"RiskId,omitempty"`
	// The status of the check item alert.
	//
	// - **1**: Failed.
	//
	// - **2**: Verifying.
	//
	// - **3**: Passed.
	//
	// - **6**: Ignored.
	//
	// example:
	//
	// 3
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DescribeCheckWarningCountRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeCheckWarningCountRequest) GoString() string {
	return s.String()
}

func (s *DescribeCheckWarningCountRequest) GetCheckId() *int64 {
	return s.CheckId
}

func (s *DescribeCheckWarningCountRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeCheckWarningCountRequest) GetRiskId() *int64 {
	return s.RiskId
}

func (s *DescribeCheckWarningCountRequest) GetStatus() *int32 {
	return s.Status
}

func (s *DescribeCheckWarningCountRequest) SetCheckId(v int64) *DescribeCheckWarningCountRequest {
	s.CheckId = &v
	return s
}

func (s *DescribeCheckWarningCountRequest) SetResourceDirectoryAccountId(v int64) *DescribeCheckWarningCountRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeCheckWarningCountRequest) SetRiskId(v int64) *DescribeCheckWarningCountRequest {
	s.RiskId = &v
	return s
}

func (s *DescribeCheckWarningCountRequest) SetStatus(v int32) *DescribeCheckWarningCountRequest {
	s.Status = &v
	return s
}

func (s *DescribeCheckWarningCountRequest) Validate() error {
	return dara.Validate(s)
}
