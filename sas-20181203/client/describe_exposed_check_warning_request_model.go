// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeExposedCheckWarningRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DescribeExposedCheckWarningRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *DescribeExposedCheckWarningRequest
	GetResourceDirectoryAccountId() *int64
	SetTypeName(v string) *DescribeExposedCheckWarningRequest
	GetTypeName() *string
	SetUuids(v string) *DescribeExposedCheckWarningRequest
	GetUuids() *string
}

type DescribeExposedCheckWarningRequest struct {
	// Specifies the language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// Specifies the type to which the baseline belongs.
	//
	// > The value of the **TypeName*	- field returned by the [DescribeRiskType](~~DescribeRiskType~~) operation.
	//
	// example:
	//
	// weak_password
	TypeName *string `json:"TypeName,omitempty" xml:"TypeName,omitempty"`
	// The UUIDs of the servers to query. Separate multiple UUIDs with commas (,).
	//
	// > You can call the [DescribeCloudCenterInstances](~~DescribeCloudCenterInstances~~) operation to obtain the UUIDs of the servers.
	//
	// example:
	//
	// 6541631a-7d47-41fd-9fef-9518113f****
	Uuids *string `json:"Uuids,omitempty" xml:"Uuids,omitempty"`
}

func (s DescribeExposedCheckWarningRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeExposedCheckWarningRequest) GoString() string {
	return s.String()
}

func (s *DescribeExposedCheckWarningRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeExposedCheckWarningRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeExposedCheckWarningRequest) GetTypeName() *string {
	return s.TypeName
}

func (s *DescribeExposedCheckWarningRequest) GetUuids() *string {
	return s.Uuids
}

func (s *DescribeExposedCheckWarningRequest) SetLang(v string) *DescribeExposedCheckWarningRequest {
	s.Lang = &v
	return s
}

func (s *DescribeExposedCheckWarningRequest) SetResourceDirectoryAccountId(v int64) *DescribeExposedCheckWarningRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeExposedCheckWarningRequest) SetTypeName(v string) *DescribeExposedCheckWarningRequest {
	s.TypeName = &v
	return s
}

func (s *DescribeExposedCheckWarningRequest) SetUuids(v string) *DescribeExposedCheckWarningRequest {
	s.Uuids = &v
	return s
}

func (s *DescribeExposedCheckWarningRequest) Validate() error {
	return dara.Validate(s)
}
