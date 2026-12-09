// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeLogShipperStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFrom(v string) *DescribeLogShipperStatusRequest
	GetFrom() *string
	SetResourceDirectoryAccountId(v int64) *DescribeLogShipperStatusRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeLogShipperStatusRequest struct {
	// The identifier of the request source. The value is fixed to **sas**.
	//
	// example:
	//
	// sas
	From *string `json:"From,omitempty" xml:"From,omitempty"`
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 1766185894104675
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeLogShipperStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeLogShipperStatusRequest) GoString() string {
	return s.String()
}

func (s *DescribeLogShipperStatusRequest) GetFrom() *string {
	return s.From
}

func (s *DescribeLogShipperStatusRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeLogShipperStatusRequest) SetFrom(v string) *DescribeLogShipperStatusRequest {
	s.From = &v
	return s
}

func (s *DescribeLogShipperStatusRequest) SetResourceDirectoryAccountId(v int64) *DescribeLogShipperStatusRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeLogShipperStatusRequest) Validate() error {
	return dara.Validate(s)
}
