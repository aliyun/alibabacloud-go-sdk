// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeBinarySecurityPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetName(v string) *DescribeBinarySecurityPolicyRequest
	GetName() *string
	SetResourceOwnerId(v int64) *DescribeBinarySecurityPolicyRequest
	GetResourceOwnerId() *int64
	SetSourceIp(v string) *DescribeBinarySecurityPolicyRequest
	GetSourceIp() *string
}

type DescribeBinarySecurityPolicyRequest struct {
	// The policy name.
	//
	// > Note: This parameter is actually required. If it is not provided, the API returns an InvalidParam (HTTP 400) error with the error message "The parameter Name should not be empty".
	//
	// example:
	//
	// policy-auto-5patxz
	Name            *string `json:"Name,omitempty" xml:"Name,omitempty"`
	ResourceOwnerId *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The source IP address of the request. You do not need to specify this parameter because the system automatically retrieves the value.
	//
	// example:
	//
	// 1.2.XXX.XXX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeBinarySecurityPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeBinarySecurityPolicyRequest) GoString() string {
	return s.String()
}

func (s *DescribeBinarySecurityPolicyRequest) GetName() *string {
	return s.Name
}

func (s *DescribeBinarySecurityPolicyRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *DescribeBinarySecurityPolicyRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeBinarySecurityPolicyRequest) SetName(v string) *DescribeBinarySecurityPolicyRequest {
	s.Name = &v
	return s
}

func (s *DescribeBinarySecurityPolicyRequest) SetResourceOwnerId(v int64) *DescribeBinarySecurityPolicyRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *DescribeBinarySecurityPolicyRequest) SetSourceIp(v string) *DescribeBinarySecurityPolicyRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeBinarySecurityPolicyRequest) Validate() error {
	return dara.Validate(s)
}
