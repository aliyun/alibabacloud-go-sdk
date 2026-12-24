// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeNotificationTargetsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddress(v string) *DescribeNotificationTargetsRequest
	GetAddress() *string
	SetChannelType(v string) *DescribeNotificationTargetsRequest
	GetChannelType() *string
	SetMaxResults(v int32) *DescribeNotificationTargetsRequest
	GetMaxResults() *int32
	SetName(v string) *DescribeNotificationTargetsRequest
	GetName() *string
}

type DescribeNotificationTargetsRequest struct {
	// example:
	//
	// ops@example.com
	Address *string `json:"address,omitempty" xml:"address,omitempty"`
	// example:
	//
	// EMAIL
	ChannelType *string `json:"channelType,omitempty" xml:"channelType,omitempty"`
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// example:
	//
	// 运维
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s DescribeNotificationTargetsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeNotificationTargetsRequest) GoString() string {
	return s.String()
}

func (s *DescribeNotificationTargetsRequest) GetAddress() *string {
	return s.Address
}

func (s *DescribeNotificationTargetsRequest) GetChannelType() *string {
	return s.ChannelType
}

func (s *DescribeNotificationTargetsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeNotificationTargetsRequest) GetName() *string {
	return s.Name
}

func (s *DescribeNotificationTargetsRequest) SetAddress(v string) *DescribeNotificationTargetsRequest {
	s.Address = &v
	return s
}

func (s *DescribeNotificationTargetsRequest) SetChannelType(v string) *DescribeNotificationTargetsRequest {
	s.ChannelType = &v
	return s
}

func (s *DescribeNotificationTargetsRequest) SetMaxResults(v int32) *DescribeNotificationTargetsRequest {
	s.MaxResults = &v
	return s
}

func (s *DescribeNotificationTargetsRequest) SetName(v string) *DescribeNotificationTargetsRequest {
	s.Name = &v
	return s
}

func (s *DescribeNotificationTargetsRequest) Validate() error {
	return dara.Validate(s)
}
