// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeBoundRamUsersResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRamIds(v []*string) *DescribeBoundRamUsersResponseBody
	GetRamIds() []*string
	SetRequestId(v string) *DescribeBoundRamUsersResponseBody
	GetRequestId() *string
}

type DescribeBoundRamUsersResponseBody struct {
	// The list of bound RAM user IDs.
	RamIds []*string `json:"RamIds,omitempty" xml:"RamIds,omitempty" type:"Repeated"`
	// The unique ID of the request.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeBoundRamUsersResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeBoundRamUsersResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeBoundRamUsersResponseBody) GetRamIds() []*string {
	return s.RamIds
}

func (s *DescribeBoundRamUsersResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeBoundRamUsersResponseBody) SetRamIds(v []*string) *DescribeBoundRamUsersResponseBody {
	s.RamIds = v
	return s
}

func (s *DescribeBoundRamUsersResponseBody) SetRequestId(v string) *DescribeBoundRamUsersResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeBoundRamUsersResponseBody) Validate() error {
	return dara.Validate(s)
}
