// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeServerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetServerId(v string) *DescribeServerRequest
	GetServerId() *string
}

type DescribeServerRequest struct {
	// The ID of the protected server.
	//
	// example:
	//
	// sr-0005qxusucbiga738e9s
	ServerId *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
}

func (s DescribeServerRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeServerRequest) GoString() string {
	return s.String()
}

func (s *DescribeServerRequest) GetServerId() *string {
	return s.ServerId
}

func (s *DescribeServerRequest) SetServerId(v string) *DescribeServerRequest {
	s.ServerId = &v
	return s
}

func (s *DescribeServerRequest) Validate() error {
	return dara.Validate(s)
}
