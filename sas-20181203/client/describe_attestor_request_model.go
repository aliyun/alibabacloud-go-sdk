// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAttestorRequest interface {
	dara.Model
	String() string
	GoString() string
	SetName(v string) *DescribeAttestorRequest
	GetName() *string
	SetResourceOwnerId(v int64) *DescribeAttestorRequest
	GetResourceOwnerId() *int64
	SetSourceIp(v string) *DescribeAttestorRequest
	GetSourceIp() *string
}

type DescribeAttestorRequest struct {
	// The name of the attestor.
	//
	// > Note: This parameter is actually required. If it is not provided, the API returns InvalidParam (HTTP 400) with the error message "The parameter Name should not be empty".
	//
	// example:
	//
	// attestor-auto-ad5316
	Name            *string `json:"Name,omitempty" xml:"Name,omitempty"`
	ResourceOwnerId *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The source IP address of the request. You do not need to specify this parameter. The system automatically retrieves it.
	//
	// example:
	//
	// 1.2.XXX.XXX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeAttestorRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAttestorRequest) GoString() string {
	return s.String()
}

func (s *DescribeAttestorRequest) GetName() *string {
	return s.Name
}

func (s *DescribeAttestorRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *DescribeAttestorRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeAttestorRequest) SetName(v string) *DescribeAttestorRequest {
	s.Name = &v
	return s
}

func (s *DescribeAttestorRequest) SetResourceOwnerId(v int64) *DescribeAttestorRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *DescribeAttestorRequest) SetSourceIp(v string) *DescribeAttestorRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeAttestorRequest) Validate() error {
	return dara.Validate(s)
}
