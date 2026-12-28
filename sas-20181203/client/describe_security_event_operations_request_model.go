// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSecurityEventOperationsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DescribeSecurityEventOperationsRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *DescribeSecurityEventOperationsRequest
	GetResourceDirectoryAccountId() *int64
	SetResourceOwnerId(v int64) *DescribeSecurityEventOperationsRequest
	GetResourceOwnerId() *int64
	SetSecurityEventId(v int64) *DescribeSecurityEventOperationsRequest
	GetSecurityEventId() *int64
	SetSourceIp(v string) *DescribeSecurityEventOperationsRequest
	GetSourceIp() *string
}

type DescribeSecurityEventOperationsRequest struct {
	// Specifies the language of the request and response messages. Default value: **zh**. Valid values:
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
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	ResourceOwnerId            *int64 `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The ID of the security alert event to handle.
	//
	// This parameter is required.
	//
	// example:
	//
	// 61352054
	SecurityEventId *int64 `json:"SecurityEventId,omitempty" xml:"SecurityEventId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 192.168.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeSecurityEventOperationsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSecurityEventOperationsRequest) GoString() string {
	return s.String()
}

func (s *DescribeSecurityEventOperationsRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeSecurityEventOperationsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeSecurityEventOperationsRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *DescribeSecurityEventOperationsRequest) GetSecurityEventId() *int64 {
	return s.SecurityEventId
}

func (s *DescribeSecurityEventOperationsRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeSecurityEventOperationsRequest) SetLang(v string) *DescribeSecurityEventOperationsRequest {
	s.Lang = &v
	return s
}

func (s *DescribeSecurityEventOperationsRequest) SetResourceDirectoryAccountId(v int64) *DescribeSecurityEventOperationsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeSecurityEventOperationsRequest) SetResourceOwnerId(v int64) *DescribeSecurityEventOperationsRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *DescribeSecurityEventOperationsRequest) SetSecurityEventId(v int64) *DescribeSecurityEventOperationsRequest {
	s.SecurityEventId = &v
	return s
}

func (s *DescribeSecurityEventOperationsRequest) SetSourceIp(v string) *DescribeSecurityEventOperationsRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeSecurityEventOperationsRequest) Validate() error {
	return dara.Validate(s)
}
