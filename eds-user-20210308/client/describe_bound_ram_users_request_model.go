// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeBoundRamUsersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *DescribeBoundRamUsersRequest
	GetBusinessChannel() *string
}

type DescribeBoundRamUsersRequest struct {
	// The channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
}

func (s DescribeBoundRamUsersRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeBoundRamUsersRequest) GoString() string {
	return s.String()
}

func (s *DescribeBoundRamUsersRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *DescribeBoundRamUsersRequest) SetBusinessChannel(v string) *DescribeBoundRamUsersRequest {
	s.BusinessChannel = &v
	return s
}

func (s *DescribeBoundRamUsersRequest) Validate() error {
	return dara.Validate(s)
}
