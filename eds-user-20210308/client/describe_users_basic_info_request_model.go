// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeUsersBasicInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *DescribeUsersBasicInfoRequest
	GetBusinessChannel() *string
	SetEndUserIds(v []*string) *DescribeUsersBasicInfoRequest
	GetEndUserIds() []*string
}

type DescribeUsersBasicInfoRequest struct {
	// The channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// The list of usernames to query.
	EndUserIds []*string `json:"EndUserIds,omitempty" xml:"EndUserIds,omitempty" type:"Repeated"`
}

func (s DescribeUsersBasicInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeUsersBasicInfoRequest) GoString() string {
	return s.String()
}

func (s *DescribeUsersBasicInfoRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *DescribeUsersBasicInfoRequest) GetEndUserIds() []*string {
	return s.EndUserIds
}

func (s *DescribeUsersBasicInfoRequest) SetBusinessChannel(v string) *DescribeUsersBasicInfoRequest {
	s.BusinessChannel = &v
	return s
}

func (s *DescribeUsersBasicInfoRequest) SetEndUserIds(v []*string) *DescribeUsersBasicInfoRequest {
	s.EndUserIds = v
	return s
}

func (s *DescribeUsersBasicInfoRequest) Validate() error {
	return dara.Validate(s)
}
