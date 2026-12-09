// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCommonTargetResultListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeCommonTargetResultListRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *DescribeCommonTargetResultListRequest
	GetSourceIp() *string
	SetType(v string) *DescribeCommonTargetResultListRequest
	GetType() *string
}

type DescribeCommonTargetResultListRequest struct {
	// The ID of the member accounts in the resource folder. The ID is an Alibaba Cloud account ID.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query the value of this parameter.
	//
	// example:
	//
	// 1766185894104675
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The IP address of the access source to query.
	//
	// example:
	//
	// 113.57.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// The type of the configuration rule. Valid values:
	//
	// - **webshell_timescan**: Web shell scan and removal.
	//
	// - **aliscriptengine**: Deep detection engine.
	//
	// - **alidetect**: Installation scope of the local file detection engine.
	//
	// - **alidetect-scan-enable**: Detection scope of the local file detection engine.
	//
	// > You can call the [ListClientUserDefineRules](~~ListClientUserDefineRules~~) and [ListSystemClientRules](~~ListSystemClientRules~~) operations to obtain more custom and system configuration rule types.
	//
	// This parameter is required.
	//
	// example:
	//
	// webshell_timescan
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeCommonTargetResultListRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeCommonTargetResultListRequest) GoString() string {
	return s.String()
}

func (s *DescribeCommonTargetResultListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeCommonTargetResultListRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeCommonTargetResultListRequest) GetType() *string {
	return s.Type
}

func (s *DescribeCommonTargetResultListRequest) SetResourceDirectoryAccountId(v int64) *DescribeCommonTargetResultListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeCommonTargetResultListRequest) SetSourceIp(v string) *DescribeCommonTargetResultListRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeCommonTargetResultListRequest) SetType(v string) *DescribeCommonTargetResultListRequest {
	s.Type = &v
	return s
}

func (s *DescribeCommonTargetResultListRequest) Validate() error {
	return dara.Validate(s)
}
