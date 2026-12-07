// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeUsersBasicInfoByWyIdRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *DescribeUsersBasicInfoByWyIdRequest
	GetBusinessChannel() *string
	SetWyIds(v []*string) *DescribeUsersBasicInfoByWyIdRequest
	GetWyIds() []*string
}

type DescribeUsersBasicInfoByWyIdRequest struct {
	// The Wuying business channel used for the request.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// The list of Wuying account IDs to query.
	WyIds []*string `json:"WyIds,omitempty" xml:"WyIds,omitempty" type:"Repeated"`
}

func (s DescribeUsersBasicInfoByWyIdRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeUsersBasicInfoByWyIdRequest) GoString() string {
	return s.String()
}

func (s *DescribeUsersBasicInfoByWyIdRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *DescribeUsersBasicInfoByWyIdRequest) GetWyIds() []*string {
	return s.WyIds
}

func (s *DescribeUsersBasicInfoByWyIdRequest) SetBusinessChannel(v string) *DescribeUsersBasicInfoByWyIdRequest {
	s.BusinessChannel = &v
	return s
}

func (s *DescribeUsersBasicInfoByWyIdRequest) SetWyIds(v []*string) *DescribeUsersBasicInfoByWyIdRequest {
	s.WyIds = v
	return s
}

func (s *DescribeUsersBasicInfoByWyIdRequest) Validate() error {
	return dara.Validate(s)
}
